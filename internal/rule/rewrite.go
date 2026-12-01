package rule

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"github.com/botforge-pro/diskcleaner/internal/report"
)

const copySuffix = ".diskcleaner-copy"

func (c *ctx) rewriteIn(n *Node) {
	all, ok := c.search([]Entry{n.rewrite})
	if !ok {
		c.broken = true
		return
	}
	for _, f := range all {
		if !c.allowed() {
			return
		}
		inner := c.child()
		inner.vars["file"] = []string{f.path}
		inner.vars["copy"] = []string{filepath.Join(filepath.Dir(f.path), "."+filepath.Base(f.path)+copySuffix)}
		inner.rewrite(n, f.path, inner.vars["copy"][0])
		if inner.broken {
			c.broken = true
			return
		}
	}
}

func (c *ctx) rewrite(n *Node, file, copy string) {
	if !c.r.DryRun && !c.clearCopy(copy) {
		return
	}
	before, ok := c.ownFile(file)
	if !ok || c.held(&Keep{Open: OpenKeep{Anything: true}}, found{path: file, kind: Files}, false) {
		return
	}
	needs, ok := c.needs(n.Needs)
	if !ok {
		return
	}
	takes := before.Blocks * 512
	if needs >= takes {
		return
	}
	var disk unix.Statfs_t
	if err := unix.Statfs(filepath.Dir(file), &disk); err != nil {
		c.r.Fail("statfs %s: %v", filepath.Dir(file), err)
		return
	}
	if free := int64(disk.Bavail) * int64(disk.Bsize); free < needs {
		c.r.Skip("%s: its copy needs %s free, and %s is", file, report.FormatKB(needs/1024), report.FormatKB(free/1024))
		return
	}
	if c.r.DryRun {
		fmt.Fprintf(c.r.Out, "WOULD REWRITE %s  %s\n", report.FormatKB((takes-needs)/1024), file)
		c.r.Count++
		c.r.KB += (takes - needs) / 1024
		return
	}
	if !c.step(n.Into, n.Timeout, copy) {
		return
	}
	defer c.clearCopy(copy)
	if !c.still(file, before) || !c.step(n.Same, n.Timeout, copy) || !c.allowed() || !c.still(file, before) {
		return
	}
	written, ok := c.ownFile(copy)
	if !ok {
		return
	}
	if written.Blocks*512 >= takes {
		c.r.Skip("%s: its copy came out no smaller, so the file stays", file)
		return
	}
	if err := os.Chmod(copy, fs.FileMode(before.Mode&0o7777)); err != nil {
		c.r.Fail("chmod %s: %v", copy, err)
		return
	}
	if !c.replace(file, copy) {
		return
	}
	freed := (takes - written.Blocks*512) / 1024
	fmt.Fprintf(c.r.Out, "REWRITE       %s  %s\n", report.FormatKB(freed), file)
	c.r.Count++
	c.r.KB += freed
}

func (c *ctx) still(file string, before unix.Stat_t) bool {
	now, ok := c.ownFile(file)
	if !ok {
		return false
	}
	if !unchanged(before, now) {
		c.r.Skip("%s: changed while its copy was written", file)
		return false
	}
	return !c.held(&Keep{Open: OpenKeep{Anything: true}}, found{path: file, kind: Files}, false)
}

func (c *ctx) replace(file, copy string) bool {
	volume, err := os.Stat(c.folder)
	if err != nil {
		c.r.Fail("stat %s: %v", c.folder, err)
		return false
	}
	e, err := openEntry(c.folder, file, device(volume))
	if err != nil {
		c.r.Skip("%s: changed since it was found: %v", file, err)
		return false
	}
	defer e.close()
	var written unix.Stat_t
	if err := unix.Fstatat(e.parent, filepath.Base(copy), &written, unix.AT_SYMLINK_NOFOLLOW); err != nil || written.Mode&unix.S_IFMT != unix.S_IFREG || written.Uid != uint32(os.Getuid()) {
		c.r.Skip("%s: its copy is no longer the file diskcleaner wrote", file)
		return false
	}
	if err := unix.Renameat(e.parent, filepath.Base(copy), e.parent, e.name); err != nil {
		c.r.Fail("replace %s with its copy: %v", file, err)
		return false
	}
	return true
}

func (c *ctx) ownFile(path string) (unix.Stat_t, bool) {
	var stat unix.Stat_t
	err := unix.Lstat(path, &stat)
	switch {
	case err != nil:
		c.r.Fail("stat %s: %v", path, err)
		return stat, false
	case stat.Mode&unix.S_IFMT != unix.S_IFREG:
		c.r.Skip("%s: not a regular file", path)
		return stat, false
	case stat.Uid != uint32(os.Getuid()):
		c.r.Skip("%s: not yours", path)
		return stat, false
	case stat.Nlink != 1:
		c.r.Skip("%s: has other names, which would keep its old data", path)
		return stat, false
	}
	return stat, true
}

func unchanged(before, now unix.Stat_t) bool {
	return before.Ino == now.Ino && before.Size == now.Size && before.Mtim == now.Mtim && before.Ctim == now.Ctim
}

func (c *ctx) needs(e *Estimate) (int64, bool) {
	args, ok := c.fillAll(e.Run)
	if !ok {
		c.broken = true
		return 0, false
	}
	words := strings.Join(args, " ")
	result := c.env.Commands.Run(c.duration(e.Timeout), args[0], args[1:]...)
	switch {
	case errors.Is(result.Err, exec.ErrNotFound), errors.Is(result.Err, fs.ErrNotExist):
		return 0, false
	case result.TimedOut:
		c.r.Fail("%s did not answer within %s", words, c.within(e.Timeout))
		return 0, false
	case result.Err != nil:
		c.r.Fail("%s: %v: %s", words, result.Err, result.Output())
		return 0, false
	}
	output := result.Output()
	var size string
	for _, line := range strings.Split(output, "\n") {
		if match := e.match.FindStringSubmatch(line); match != nil {
			size = strings.TrimSpace(match[1])
		}
	}
	if bytes, err := strconv.ParseInt(size, 10, 64); err == nil {
		return bytes, true
	}
	if kb, ok := report.SizeKB(size); ok {
		return kb * 1024, true
	}
	c.r.Fail("%s: cannot read the size of the copy from its output: %s", words, output)
	return 0, false
}

func (c *ctx) step(command []string, timeout Amount, copy string) bool {
	args, ok := c.fillAll(command)
	if !ok {
		c.broken = true
		return false
	}
	if _, ok := c.command(args, timeout); !ok {
		c.clearCopy(copy)
		return false
	}
	return true
}

func (c *ctx) clearCopy(copy string) bool {
	info, err := os.Lstat(copy)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return true
	case err != nil:
		c.r.Fail("stat %s: %v", copy, err)
		return false
	case !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()):
		c.r.Fail("%s: not a file of yours, so not a copy diskcleaner wrote", copy)
		return false
	}
	if err := os.Remove(copy); err != nil && !errors.Is(err, fs.ErrNotExist) {
		c.r.Fail("rm %s: %v", copy, err)
		return false
	}
	return true
}
