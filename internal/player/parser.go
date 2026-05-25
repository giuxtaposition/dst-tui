package player

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
)

var clientAuthRe = regexp.MustCompile(`Client authenticated: \(([A-Za-z0-9_]+)\) (.+)`)

type Parser interface {
	ParseFromLog(logPath string) ([]Player, error)
}

type FileParser struct{}

func (FileParser) ParseFromLog(logPath string) ([]Player, error) {
	f, err := os.Open(logPath)
	if err != nil {
		return nil, fmt.Errorf("open log %s: %w", logPath, err)
	}
	defer f.Close()
	return Parse(f), nil
}

// Parse extracts unique players from any reader containing DST server log lines.
// Later entries for the same KUID overwrite earlier ones (captures latest name).
func Parse(r io.Reader) []Player {
	seen := make(map[string]Player)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		m := clientAuthRe.FindStringSubmatch(scanner.Text())
		if m == nil {
			continue
		}
		kuid, name := m[1], m[2]
		seen[kuid] = Player{KUID: kuid, Name: name}
	}
	players := make([]Player, 0, len(seen))
	for _, p := range seen {
		players = append(players, p)
	}
	sort.Slice(players, func(i, j int) bool {
		return players[i].Name < players[j].Name
	})
	return players
}
