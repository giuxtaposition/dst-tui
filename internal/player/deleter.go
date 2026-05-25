package player

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"time"
)

type FileOps interface {
	FindSessionDir(searchRoot, kuid string) (string, bool)
	CopyDir(src, dst string) error
	RemoveAll(path string) error
	MkdirAll(path string, perm fs.FileMode) error
}

type Deleter interface {
	Delete(p Player) ([]DeleteResult, error)
}

type DeleteResult struct {
	Shard      string
	SessionDir string
	BackupDest string
	Skipped    bool
}

type FSDeleter struct {
	ClusterDir string
	BackupDir  string
	FileOps    FileOps
}

func (d FSDeleter) Delete(p Player) ([]DeleteResult, error) {
	timestamp := time.Now().Format("20060102_150405")
	backupDest := filepath.Join(d.BackupDir, fmt.Sprintf("%s_%s", p.KUID, timestamp))

	if err := d.FileOps.MkdirAll(backupDest, 0o755); err != nil {
		return nil, fmt.Errorf("create backup dir: %w", err)
	}

	shards := []string{"Master", "Caves"}
	results := make([]DeleteResult, 0, len(shards))

	for _, shard := range shards {
		searchRoot := filepath.Join(d.ClusterDir, shard, "save", "session")
		sessionDir, found := d.FileOps.FindSessionDir(searchRoot, p.KUID+"_")
		result := DeleteResult{Shard: shard, Skipped: !found}

		if !found {
			results = append(results, result)
			continue
		}

		result.SessionDir = sessionDir
		result.BackupDest = filepath.Join(backupDest, shard)

		if err := d.FileOps.CopyDir(sessionDir, result.BackupDest); err != nil {
			return nil, fmt.Errorf("backup %s/%s: %w", shard, p.KUID, err)
		}
		if err := d.FileOps.RemoveAll(sessionDir); err != nil {
			return nil, fmt.Errorf("remove %s/%s: %w", shard, p.KUID, err)
		}
		results = append(results, result)
	}

	return results, nil
}
