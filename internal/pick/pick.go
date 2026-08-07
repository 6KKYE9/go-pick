package pick

import (
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Entry struct {
	Path string
	Name string
	Dir  string
}

func Find(root, ext, namePat string) ([]Entry, error) {
	var out []Entry
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if ext != "" && !strings.HasSuffix(strings.ToLower(d.Name()), strings.ToLower(ext)) {
			return nil
		}
		if namePat != "" && !strings.Contains(strings.ToLower(d.Name()), strings.ToLower(namePat)) {
			return nil
		}
		out = append(out, Entry{
			Path: path,
			Name: d.Name(),
			Dir:  filepath.Dir(path),
		})
		return nil
	})
	return out, err
}

func CopyFiles(entries []Entry, destDir string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		src, err := os.Open(e.Path)
		if err != nil {
			return err
		}
		dst, err := os.Create(filepath.Join(destDir, e.Name))
		if err != nil {
			src.Close()
			return err
		}
		_, err = io.Copy(dst, src)
		src.Close()
		dst.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func MoveFiles(entries []Entry, destDir string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		dst := filepath.Join(destDir, e.Name)
		if err := os.Rename(e.Path, dst); err != nil {
			return err
		}
	}
	return nil
}
