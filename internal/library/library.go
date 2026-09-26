package library

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// MaidataFileName is the chart data file every song folder must contain.
const MaidataFileName = "maidata.txt"

// Song is one song folder inside the charts directory.
type Song struct {
	Dir         string
	Rel         string
	MaidataPath string
}

// Scan returns every song folder, sorted by relative path.
func Scan(root string) ([]Song, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("scan charts dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scan charts dir: %s is not a directory", root)
	}

	var songs []Song
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("walk %s: %w", path, err)
		}
		if d.IsDir() || d.Name() != MaidataFileName {
			return nil
		}
		dir := filepath.Dir(path)
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			return fmt.Errorf("relativize %s: %w", dir, err)
		}
		songs = append(songs, Song{Dir: dir, Rel: rel, MaidataPath: path})
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(songs, func(i, j int) bool { return songs[i].Rel < songs[j].Rel })
	return songs, nil
}
