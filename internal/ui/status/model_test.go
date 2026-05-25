package status_test

import (
	"errors"
	"testing"

	"dst-tui/internal/systemd"
	"dst-tui/internal/ui/status"
)

type mockChecker struct {
	services map[string]systemd.Service
	err      error
}

func (m mockChecker) Check(name string) (systemd.Service, error) {
	if m.err != nil {
		return systemd.Service{}, m.err
	}
	svc, ok := m.services[name]
	if !ok {
		return systemd.Service{Name: name, Status: systemd.StatusUnknown}, nil
	}
	return svc, nil
}

func TestStatusModel_UpdatesServicesOnStatusMsg(t *testing.T) {
	checker := mockChecker{}
	m := status.New(checker, []string{"dst-master"})

	services := []systemd.Service{{Name: "dst-master", Status: systemd.StatusActive, Sub: "running"}}
	updated, _ := m.Update(status.StatusMsg(services))

	if len(updated.Services()) != 1 {
		t.Fatalf("expected 1 service, got %d", len(updated.Services()))
	}
	if updated.Services()[0].Status != systemd.StatusActive {
		t.Errorf("expected StatusActive, got %v", updated.Services()[0].Status)
	}
}

func TestStatusModel_StoresErrorOnErrMsg(t *testing.T) {
	checker := mockChecker{}
	m := status.New(checker, []string{"dst-master"})

	updated, _ := m.Update(status.ErrMsg{Err: errors.New("connection refused")})

	if !updated.HasError() {
		t.Error("expected model to have error after ErrMsg")
	}
}

func TestStatusModel_ClearsErrorOnNextStatusMsg(t *testing.T) {
	checker := mockChecker{}
	m := status.New(checker, []string{"dst-master"})

	m, _ = m.Update(status.ErrMsg{Err: errors.New("connection refused")})
	services := []systemd.Service{{Name: "dst-master", Status: systemd.StatusActive}}
	m, _ = m.Update(status.StatusMsg(services))

	if m.HasError() {
		t.Error("expected error to be cleared after successful StatusMsg")
	}
}
