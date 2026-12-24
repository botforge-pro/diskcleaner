//go:build realtools

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/botforge-pro/diskcleaner/internal/process"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	downloadWithin = 15 * time.Minute
	startWithin    = 2 * time.Minute
	finishWithin   = 2 * time.Minute
	goneWithin     = 30 * time.Second
)

type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

type proc struct {
	pid     string
	parent  string
	program string
	command string
}

type toolRun struct {
	t       *testing.T
	cmd     *exec.Cmd
	output  lockedBuffer
	exited  chan struct{}
	started string
	signal  string
	seen    map[string]proc
}

func start(t *testing.T, dir string, env []string, name string, args ...string) *toolRun {
	r := &toolRun{t: t, exited: make(chan struct{}), started: filepath.Join(dir, "STARTED"), signal: filepath.Join(dir, "GO"), seen: map[string]proc{}}
	r.cmd = exec.Command(name, args...)
	r.cmd.Dir = dir
	r.cmd.Env = append(os.Environ(), env...)
	r.cmd.Stdout = &r.output
	r.cmd.Stderr = &r.output
	r.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	require.NoError(t, r.cmd.Start(), "%s must be on PATH", name)
	go func() {
		_ = r.cmd.Wait()
		close(r.exited)
	}()
	t.Cleanup(r.stop)
	return r
}

func (r *toolRun) waitUntilStarted(within time.Duration) {
	r.waitUntil(within, "its task to start", func() bool {
		_, err := os.Stat(r.started)
		return err == nil
	})
}

func (r *toolRun) waitUntil(within time.Duration, what string, started func() bool) {
	deadline := time.Now().Add(within)
	for {
		r.look()
		if started() {
			r.look()
			return
		}
		select {
		case <-r.exited:
			r.t.Fatalf("%s exited while waiting for %s:\n%s", r.cmd, what, r.output.String())
		case <-time.After(100 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("%s: no sign of %s within %s:\n%s", r.cmd, what, within, r.output.String())
		}
	}
}

func (r *toolRun) look() {
	all := listProcesses(r.t)
	tree := map[string]bool{fmt.Sprint(r.cmd.Process.Pid): true}
	for grew := true; grew; {
		grew = false
		for _, p := range all {
			if !tree[p.pid] && tree[p.parent] {
				tree[p.pid] = true
				grew = true
			}
		}
	}
	for _, p := range all {
		if tree[p.pid] {
			r.seen[p.pid] = p
		}
	}
}

func listProcesses(t *testing.T) []proc {
	programs := psColumns(t, "pid=,ppid=,comm=")
	commands := map[string]string{}
	for _, fields := range psColumns(t, "pid=,args=") {
		commands[fields[0]] = strings.Join(fields[1:], " ")
	}
	var all []proc
	for _, fields := range programs {
		if len(fields) < 3 {
			continue
		}
		all = append(all, proc{pid: fields[0], parent: fields[1], program: strings.Join(fields[2:], " "), command: commands[fields[0]]})
	}
	return all
}

func psColumns(t *testing.T, columns string) [][]string {
	out, err := exec.Command("ps", "-axww", "-o", columns).Output()
	require.NoError(t, err)
	var rows [][]string
	for _, line := range strings.Split(string(out), "\n") {
		if fields := strings.Fields(line); len(fields) > 1 {
			rows = append(rows, fields)
		}
	}
	return rows
}

func (r *toolRun) named(base string) []proc {
	var found []proc
	for _, p := range r.seen {
		if filepath.Base(p.program) == base || strings.HasSuffix(filepath.Base(p.program), base) {
			found = append(found, p)
		}
	}
	return found
}

func (r *toolRun) mustMatch(group string, role string, procs []proc) {
	r.t.Helper()
	if !assert.NotEmpty(r.t, procs, "no %s was seen under %s", role, r.cmd) {
		r.dump()
		return
	}
	pattern := strings.Join(builtinGroups[group], "|")
	pids, err := process.Pids(pattern)
	require.NoError(r.t, err)
	alive := r.alive()
	checked := 0
	for _, p := range procs {
		if alive[p.pid] != p.program {
			continue
		}
		checked++
		assert.Contains(r.t, pids, p.pid, "group %s does not match the %s; its line for a step test:\n  running: [{command: %q}]", group, role, p.command)
	}
	assert.NotZero(r.t, checked, "every %s seen under %s had exited before the check", role, r.cmd)
}

func (r *toolRun) dump() {
	r.t.Helper()
	var lines []string
	for _, p := range r.seen {
		line := fmt.Sprintf("%s %s %s", p.pid, p.parent, p.command)
		if len(line) > 300 {
			line = line[:300] + " …"
		}
		lines = append(lines, line)
	}
	slices.Sort(lines)
	r.t.Logf("processes seen under %s:\n%s\noutput:\n%s", r.cmd, strings.Join(lines, "\n"), r.output.String())
}

func (r *toolRun) alive() map[string]string {
	alive := map[string]string{}
	for _, p := range listProcesses(r.t) {
		alive[p.pid] = p.program
	}
	return alive
}

func (r *toolRun) left() []int {
	alive := r.alive()
	var left []int
	for pid, p := range r.seen {
		var n int
		if _, err := fmt.Sscan(pid, &n); err == nil && alive[pid] == p.program {
			left = append(left, n)
		}
	}
	return left
}

func (r *toolRun) stop() {
	_ = os.WriteFile(r.signal, nil, 0o644)
	select {
	case <-r.exited:
	case <-time.After(finishWithin):
	}
	for _, pid := range r.left() {
		_ = syscall.Kill(pid, syscall.SIGTERM)
	}
	deadline := time.Now().Add(goneWithin)
	for len(r.left()) > 0 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	for _, pid := range r.left() {
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	if r.t.Failed() {
		r.dump()
	}
}

func waitingTask(dir string) string {
	return fmt.Sprintf(`tasks.register("waitForSignal") {
    doLast {
        new File(%q).createNewFile()
        def signal = new File(%q)
        while (!signal.exists()) { Thread.sleep(50) }
    }
}
`, filepath.Join(dir, "STARTED"), filepath.Join(dir, "GO"))
}

func gradleProject(t *testing.T) (string, []string) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "settings.gradle"), []byte("rootProject.name = 'waiting'\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "build.gradle"), []byte(waitingTask(dir)), 0o644))
	return dir, []string{"GRADLE_USER_HOME=" + t.TempDir()}
}

func checkGradle(t *testing.T, r *toolRun, within time.Duration) {
	r.waitUntilStarted(within)
	client := r.seen[fmt.Sprint(r.cmd.Process.Pid)]
	r.mustMatch("gradle", "Gradle client", []proc{client})
	var daemons []proc
	for _, p := range r.named("java") {
		if p.pid != client.pid {
			daemons = append(daemons, p)
		}
	}
	r.mustMatch("gradle-daemons", "Gradle daemon", daemons)
}

func TestRealToolGradle(t *testing.T) {
	dir, env := gradleProject(t)
	checkGradle(t, start(t, dir, env, "gradle", "--no-configuration-cache", "-q", "waitForSignal"), startWithin)
}

func gradle(t *testing.T, dir string, env []string, args ...string) {
	cmd := exec.Command("gradle", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "gradle %s: %s", strings.Join(args, " "), out)
}

func TestRealToolGradleWrapper(t *testing.T) {
	dir, env := gradleProject(t)
	_, writer := gradleProject(t)
	t.Cleanup(func() {
		gradle(t, dir, writer, "-q", "--stop")
		gradle(t, dir, env, "-q", "--stop")
	})
	gradle(t, dir, writer, "-q", "wrapper")
	checkGradle(t, start(t, dir, env, "./gradlew", "--no-configuration-cache", "-q", "waitForSignal"), downloadWithin)
}

func swiftPackage(t *testing.T, manifestWaits bool) string {
	dir := t.TempDir()
	manifestWait := ""
	if manifestWaits {
		manifestWait = fmt.Sprintf("import Foundation\nwhile !FileManager.default.fileExists(atPath: %q) { usleep(50000) }\n", filepath.Join(dir, "GO"))
	}
	wait := fmt.Sprintf(`FileManager.default.createFile(atPath: %q, contents: nil)
while !FileManager.default.fileExists(atPath: %q) { usleep(50000) }
`, filepath.Join(dir, "STARTED"), filepath.Join(dir, "GO"))
	files := map[string]string{
		"Package.swift": `// swift-tools-version:5.9
import PackageDescription
` + manifestWait + `let package = Package(name: "Waiting", targets: [
    .target(name: "Signal"),
    .testTarget(name: "SignalTests", dependencies: ["Signal"]),
])
`,
		"Sources/Signal/Signal.swift":         "public let signal = 1\n",
		"Tests/SignalTests/SignalTests.swift": "import Foundation\nimport XCTest\nfinal class SignalTests: XCTestCase {\n    func testWaits() {\n" + wait + "    }\n}\n",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	}
	return dir
}

func TestRealToolSwiftBuild(t *testing.T) {
	r := start(t, swiftPackage(t, true), nil, "swift", "build")
	r.waitUntil(startWithin, "the manifest being run", func() bool {
		for _, p := range r.seen {
			if strings.Contains(p.command, "-manifest -fileno") {
				return true
			}
		}
		return false
	})
	r.mustMatch("swiftpm", "swift-build", r.named("swift-build"))
}

func TestRealToolSwiftTest(t *testing.T) {
	r := start(t, swiftPackage(t, false), nil, "swift", "test")
	r.waitUntilStarted(startWithin)
	r.mustMatch("swiftpm", "swift-test", r.named("swift-test"))
}

func TestRealToolXcodebuild(t *testing.T) {
	dir := swiftPackage(t, false)
	r := start(t, dir, nil, "xcodebuild", "test", "-scheme", "Waiting-Package", "-destination", "platform=macOS", "-derivedDataPath", filepath.Join(dir, "DerivedData"), "-resultBundlePath", filepath.Join(dir, "Result.xcresult"))
	r.waitUntilStarted(startWithin)
	r.mustMatch("xcodebuild", "xcodebuild", r.named("xcodebuild"))
	r.mustMatch("xcode", "Xcode build service", r.named("BuildService"))
}
