package player_test

import (
	"strings"
	"testing"

	"dst-tui/internal/player"
)

func TestParse_SingleAuthLine(t *testing.T) {
	log := "Client authenticated: (KU_abc123) Giulia"

	got := player.Parse(strings.NewReader(log))

	if len(got) != 1 {
		t.Fatalf("expected 1 player, got %d", len(got))
	}
	if got[0].KUID != "KU_abc123" {
		t.Errorf("KUID: expected KU_abc123, got %s", got[0].KUID)
	}
	if got[0].Name != "Giulia" {
		t.Errorf("Name: expected Giulia, got %s", got[0].Name)
	}
}

func TestParse_DeduplicatesSameKUID(t *testing.T) {
	log := "Client authenticated: (KU_abc123) Giulia\nClient authenticated: (KU_abc123) GiuliaRenamed"

	got := player.Parse(strings.NewReader(log))

	if len(got) != 1 {
		t.Fatalf("expected 1 player after dedup, got %d", len(got))
	}
	if got[0].Name != "GiuliaRenamed" {
		t.Errorf("expected latest name GiuliaRenamed, got %s", got[0].Name)
	}
}

func TestParse_MultiplePlayers(t *testing.T) {
	log := "Client authenticated: (KU_aaa) Alice\nClient authenticated: (KU_bbb) Bob"

	got := player.Parse(strings.NewReader(log))

	if len(got) != 2 {
		t.Fatalf("expected 2 players, got %d", len(got))
	}
}

func TestParse_EmptyLog(t *testing.T) {
	got := player.Parse(strings.NewReader(""))

	if len(got) != 0 {
		t.Errorf("expected 0 players, got %d", len(got))
	}
}

func TestParse_IgnoresIrrelevantLines(t *testing.T) {
	log := "[00:01:23]: Some other log line\n[00:01:24]: Sim Paused"

	got := player.Parse(strings.NewReader(log))

	if len(got) != 0 {
		t.Errorf("expected 0 players, got %d", len(got))
	}
}

func TestParse_SortsAlphabetically(t *testing.T) {
	log := "Client authenticated: (KU_zzz) Zara\nClient authenticated: (KU_aaa) Alice"

	got := player.Parse(strings.NewReader(log))

	if got[0].Name != "Alice" {
		t.Errorf("expected Alice first, got %s", got[0].Name)
	}
	if got[1].Name != "Zara" {
		t.Errorf("expected Zara second, got %s", got[1].Name)
	}
}
