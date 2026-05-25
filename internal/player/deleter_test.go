package player_test

import (
	"errors"
	"io/fs"
	"testing"

	"dst-tui/internal/player"
)

type mockFileOps struct {
	findResult  map[string]string
	copyErr     error
	removeErr   error
	mkdirErr    error
	copyCalls   []string
	removeCalls []string
}

func (m *mockFileOps) FindSessionDir(searchRoot, _ string) (string, bool) {
	path, ok := m.findResult[searchRoot]
	return path, ok
}

func (m *mockFileOps) CopyDir(src, _ string) error {
	m.copyCalls = append(m.copyCalls, src)
	return m.copyErr
}

func (m *mockFileOps) RemoveAll(path string) error {
	m.removeCalls = append(m.removeCalls, path)
	return m.removeErr
}

func (m *mockFileOps) MkdirAll(_ string, _ fs.FileMode) error {
	return m.mkdirErr
}

func TestFSDeleter_DeletesBothShards(t *testing.T) {
	ops := &mockFileOps{
		findResult: map[string]string{
			"/cluster/Master/save/session": "/cluster/Master/save/session/KU_abc_",
			"/cluster/Caves/save/session":  "/cluster/Caves/save/session/KU_abc_",
		},
	}
	d := player.FSDeleter{
		ClusterDir: "/cluster",
		BackupDir:  "/backups",
		FileOps:    ops,
	}

	results, err := d.Delete(player.Player{KUID: "KU_abc", Name: "Giulia"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ops.removeCalls) != 2 {
		t.Errorf("expected 2 remove calls, got %d", len(ops.removeCalls))
	}
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

func TestFSDeleter_SkipsShardWhenNoSession(t *testing.T) {
	ops := &mockFileOps{
		findResult: map[string]string{
			"/cluster/Master/save/session": "/cluster/Master/save/session/KU_abc_",
		},
	}
	d := player.FSDeleter{
		ClusterDir: "/cluster",
		BackupDir:  "/backups",
		FileOps:    ops,
	}

	results, err := d.Delete(player.Player{KUID: "KU_abc", Name: "Giulia"})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ops.removeCalls) != 1 {
		t.Errorf("expected 1 remove call (only master), got %d", len(ops.removeCalls))
	}
	if !results[1].Skipped {
		t.Error("expected caves result to be skipped")
	}
}

func TestFSDeleter_ReturnsErrorOnCopyFailure(t *testing.T) {
	ops := &mockFileOps{
		findResult: map[string]string{
			"/cluster/Master/save/session": "/cluster/Master/save/session/KU_abc_",
		},
		copyErr: errors.New("disk full"),
	}
	d := player.FSDeleter{
		ClusterDir: "/cluster",
		BackupDir:  "/backups",
		FileOps:    ops,
	}

	_, err := d.Delete(player.Player{KUID: "KU_abc"})

	if err == nil {
		t.Error("expected error on copy failure, got nil")
	}
}
