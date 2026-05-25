package players_test

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"dst-tui/internal/player"
	"dst-tui/internal/ui/players"
)

type mockParser struct {
	result []player.Player
	err    error
}

func (m mockParser) ParseFromLog(_ string) ([]player.Player, error) {
	return m.result, m.err
}

type mockDeleter struct {
	results []player.DeleteResult
	err     error
}

func (m mockDeleter) Delete(_ player.Player) ([]player.DeleteResult, error) {
	return m.results, m.err
}

func playerList() []player.Player {
	return []player.Player{
		{KUID: "KU_aaa", Name: "Alice"},
		{KUID: "KU_bbb", Name: "Bob"},
	}
}

func TestPlayersModel_LoadsPlayersOnInit(t *testing.T) {
	parser := mockParser{result: playerList()}
	m := players.New(parser, mockDeleter{}, "/log")

	updated, _ := m.Update(players.PlayersLoadedMsg(playerList()))

	if len(updated.Players()) != 2 {
		t.Fatalf("expected 2 players, got %d", len(updated.Players()))
	}
}

func TestPlayersModel_MoveCursorDown(t *testing.T) {
	parser := mockParser{result: playerList()}
	m := players.New(parser, mockDeleter{}, "/log")
	m, _ = m.Update(players.PlayersLoadedMsg(playerList()))

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")})

	if m.Cursor() != 1 {
		t.Errorf("expected cursor 1, got %d", m.Cursor())
	}
}

func TestPlayersModel_CursorDoesNotGoAboveZero(t *testing.T) {
	parser := mockParser{result: playerList()}
	m := players.New(parser, mockDeleter{}, "/log")
	m, _ = m.Update(players.PlayersLoadedMsg(playerList()))

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")})

	if m.Cursor() != 0 {
		t.Errorf("expected cursor to stay at 0, got %d", m.Cursor())
	}
}

func TestPlayersModel_ErrorOnParserFailure(t *testing.T) {
	m := players.New(mockParser{}, mockDeleter{}, "/log")

	m, _ = m.Update(players.ErrMsg{Err: errors.New("log not found")})

	if !m.HasError() {
		t.Error("expected model to have error")
	}
}
