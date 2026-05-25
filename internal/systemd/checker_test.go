package systemd_test

import (
	"errors"
	"testing"

	"dst-tui/internal/systemd"
)

type mockRunner struct {
	output []byte
	err    error
}

func (m mockRunner) Output(_ string, _ ...string) ([]byte, error) {
	return m.output, m.err
}

func TestSystemdChecker_ActiveRunningService(t *testing.T) {
	runner := mockRunner{output: []byte("ActiveState=active\nSubState=running\n")}
	checker := systemd.SystemdChecker{Runner: runner}

	svc, err := checker.Check("dst-master")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc.Status != systemd.StatusActive {
		t.Errorf("expected StatusActive, got %v", svc.Status)
	}
	if svc.Sub != "running" {
		t.Errorf("expected sub=running, got %s", svc.Sub)
	}
}

func TestSystemdChecker_InactiveService(t *testing.T) {
	runner := mockRunner{output: []byte("ActiveState=inactive\nSubState=dead\n")}
	checker := systemd.SystemdChecker{Runner: runner}

	svc, err := checker.Check("dst-master")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc.Status != systemd.StatusInactive {
		t.Errorf("expected StatusInactive, got %v", svc.Status)
	}
}

func TestSystemdChecker_FailedService(t *testing.T) {
	runner := mockRunner{output: []byte("ActiveState=failed\nSubState=failed\n")}
	checker := systemd.SystemdChecker{Runner: runner}

	svc, err := checker.Check("dst-caves")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if svc.Status != systemd.StatusFailed {
		t.Errorf("expected StatusFailed, got %v", svc.Status)
	}
}

func TestSystemdChecker_PropagatesRunnerError(t *testing.T) {
	runner := mockRunner{err: errors.New("command not found")}
	checker := systemd.SystemdChecker{Runner: runner}

	_, err := checker.Check("dst-master")

	if err == nil {
		t.Error("expected error from runner, got nil")
	}
}
