package systemd

import (
	"fmt"
	"os/exec"
	"strings"
)

type CommandRunner interface {
	Output(name string, args ...string) ([]byte, error)
}

type ExecRunner struct{}

func (ExecRunner) Output(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).Output()
}

type SystemdChecker struct {
	Runner CommandRunner
}

func (c SystemdChecker) Check(name string) (Service, error) {
	out, err := c.Runner.Output("systemctl", "show", name, "--property=ActiveState,SubState", "--no-pager")
	if err != nil {
		return Service{Name: name, Status: StatusUnknown}, fmt.Errorf("systemctl show %s: %w", name, err)
	}

	props := parseProperties(string(out))
	svc := Service{
		Name: name,
		Sub:  props["SubState"],
	}

	switch props["ActiveState"] {
	case "active":
		svc.Status = StatusActive
	case "inactive":
		svc.Status = StatusInactive
	case "failed":
		svc.Status = StatusFailed
	default:
		svc.Status = StatusUnknown
	}

	return svc, nil
}

func parseProperties(output string) map[string]string {
	props := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		props[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return props
}
