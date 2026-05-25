package player

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

type OSFileOps struct{}

func (OSFileOps) FindSessionDir(searchRoot, kuid string) (string, bool) {
	pattern := filepath.Join(searchRoot, "*", kuid)
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		// Try direct child
		direct := filepath.Join(searchRoot, kuid)
		if _, err := os.Stat(direct); err == nil {
			return direct, true
		}
		return "", false
	}
	return matches[0], true
}

func (OSFileOps) CopyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)

		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func (OSFileOps) RemoveAll(path string) error {
	return os.RemoveAll(path)
}

func (OSFileOps) MkdirAll(path string, perm fs.FileMode) error {
	return os.MkdirAll(path, perm)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
