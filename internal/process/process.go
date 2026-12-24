package process

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

func Running(pattern string) (bool, error) {
	pids, err := Pids(pattern)
	return len(pids) > 0, err
}

func Pids(pattern string) ([]string, error) {
	stdout, err := run("pgrep", "-f", pattern)
	if err != nil {
		return nil, err
	}
	return strings.Fields(stdout), nil
}

func CPUTimes(pids []string) (string, error) {
	if len(pids) == 0 {
		return "", nil
	}
	stdout, err := run("ps", "-o", "pid=,time=", "-p", strings.Join(pids, ","))
	if err != nil {
		return "", err
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	for i, line := range lines {
		lines[i] = strings.Join(strings.Fields(line), " ")
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n"), nil
}

type Child struct {
	Pid     string
	Parent  string
	Command string
}

func Children(pids []string) ([]Child, error) {
	if len(pids) == 0 {
		return nil, nil
	}
	stdout, err := run("ps", "-axww", "-o", "pid=,ppid=,command=")
	if err != nil {
		return nil, err
	}
	var children []Child
	for _, line := range strings.Split(stdout, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || !slices.Contains(pids, fields[1]) {
			continue
		}
		children = append(children, Child{Pid: fields[0], Parent: fields[1], Command: strings.Join(fields[2:], " ")})
	}
	return children, nil
}

func Terminate(pids []string) error {
	var errs []error
	for _, pid := range pids {
		number, err := strconv.Atoi(pid)
		if err != nil {
			errs = append(errs, fmt.Errorf("pid %q: %w", pid, err))
			continue
		}
		if err := syscall.Kill(number, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
			errs = append(errs, fmt.Errorf("pid %d: %w", number, err))
		}
	}
	return errors.Join(errs...)
}

func run(name string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.Command(name, args...)
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 && stderr.Len() == 0 {
		return stdout.String(), nil
	}
	if err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}
