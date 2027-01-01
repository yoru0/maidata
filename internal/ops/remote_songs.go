package ops

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/library"
)

type SongSource interface {
	ListFolders(ctx context.Context, folderIDs []string) (map[string][]drive.File, error)
	ReadFile(ctx context.Context, file drive.File) ([]byte, error)
}

type SongClient interface {
	SongSource
	Downloader
}

type RemoteSong struct {
	Name  string
	Files []drive.File
}

func FindMissingSongs(ctx context.Context, source SongSource, chartsDir string, version drive.File, progress ProgressFunc) ([]RemoteSong, *Report, error) {
	owned, err := ownedSongs(chartsDir, version.Name)
	if err != nil {
		return nil, nil, err
	}
	listing, err := source.ListFolders(ctx, []string{version.ID})
	if err != nil {
		return nil, nil, err
	}

	report := &Report{}
	names := make(map[string]string)
	taken := make(map[string]bool)
	var ids []string
	for _, folder := range listing[version.ID] {
		if !folder.IsFolder() {
			continue
		}
		report.Processed++
		name, err := localName(folder.Name)
		if err != nil {
			report.addError(progress, err)
			continue
		}
		key := songKey(name)
		if taken[key] {
			report.addError(progress, fmt.Errorf("%s: another song has the same folder name", folder.Name))
			continue
		}
		taken[key] = true
		if owned[key] {
			continue
		}
		names[folder.ID] = name
		ids = append(ids, folder.ID)
	}

	files, err := source.ListFolders(ctx, ids)
	if err != nil {
		return nil, report, err
	}
	var songs []RemoteSong
	for _, id := range ids {
		song, err := newRemoteSong(names[id], files[id], report, progress)
		if err != nil {
			report.addError(progress, err)
			continue
		}
		if _, ok := song.maidata(); !ok {
			report.addError(progress, fmt.Errorf("%s: no %s found", song.Name, library.MaidataFileName))
			continue
		}
		report.Changed++
		songs = append(songs, song)
	}
	slices.SortFunc(songs, func(a, b RemoteSong) int { return strings.Compare(a.Name, b.Name) })
	return songs, report, nil
}

func SelectSongs(ctx context.Context, source SongSource, songs []RemoteSong, options AddOptions, progress ProgressFunc) ([]RemoteSong, *Report, error) {
	type download struct {
		data []byte
		err  error
	}
	downloads := make([]download, len(songs))
	report := &Report{}
	err := forEachParallel(ctx, len(songs), func(ctx context.Context, i int) error {
		file, ok := songs[i].maidata()
		if !ok {
			downloads[i].err = fmt.Errorf("no %s found", library.MaidataFileName)
			return nil
		}
		downloads[i].data, downloads[i].err = source.ReadFile(ctx, file)
		return downloads[i].err
	})
	if err != nil {
		return nil, report, err
	}
	var kept []RemoteSong
	for i, song := range songs {
		report.Processed++
		if err := downloads[i].err; err != nil {
			report.addError(progress, fmt.Errorf("%s: %w", song.Name, err))
			continue
		}
		reason, err := skipReason(downloads[i].data, options)
		if err != nil {
			report.addError(progress, fmt.Errorf("%s: %w", song.Name, err))
		}
		if reason != "" {
			emit(progress, fmt.Sprintf("skipped %s: %s", song.Name, reason))
			continue
		}
		report.Changed++
		kept = append(kept, song)
	}
	return kept, report, nil
}

func newRemoteSong(name string, files []drive.File, report *Report, progress ProgressFunc) (RemoteSong, error) {
	song := RemoteSong{Name: name}
	taken := make(map[string]bool)
	for _, file := range files {
		if !file.IsDownloadable() {
			report.addError(progress, fmt.Errorf("%s: %s is a folder or Google document and is left out", name, file.Name))
			continue
		}
		fileName, err := localName(file.Name)
		if err != nil {
			return song, fmt.Errorf("%s: %w", name, err)
		}
		key := songKey(fileName)
		if taken[key] {
			return song, fmt.Errorf("%s: two files are named %s", name, fileName)
		}
		taken[key] = true
		file.Name = fileName
		song.Files = append(song.Files, file)
	}
	return song, nil
}

func (s RemoteSong) withoutVideos() RemoteSong {
	s.Files = slices.DeleteFunc(slices.Clone(s.Files), func(f drive.File) bool {
		return strings.EqualFold(filepath.Ext(f.Name), ".mp4")
	})
	return s
}

func (s RemoteSong) maidata() (drive.File, bool) {
	i := slices.IndexFunc(s.Files, func(f drive.File) bool { return f.Name == library.MaidataFileName })
	if i < 0 {
		return drive.File{}, false
	}
	return s.Files[i], true
}

func skipReason(data []byte, options AddOptions) (string, error) {
	c, err := chart.Parse(data)
	if err != nil {
		return "", fmt.Errorf("kept: %w", err)
	}
	if c.IsUtage() {
		return "utage song", nil
	}
	if !options.RemoveSongs {
		return "", nil
	}
	highest, below, err := belowMinimum(c, options.Minimum)
	if err != nil || !below {
		return "", err
	}
	return fmt.Sprintf("highest level %s is below %s", highest, options.Minimum), nil
}

func ownedSongs(chartsDir, version string) (map[string]bool, error) {
	name, err := localName(version)
	if err != nil {
		return nil, err
	}
	folders, err := songFolders(filepath.Join(chartsDir, name))
	if err != nil {
		return nil, err
	}
	if len(folders) == 0 {
		folders, err = archive.SongFolders(packPath(chartsDir, name))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
	}
	owned := make(map[string]bool, len(folders))
	for _, folder := range folders {
		owned[songKey(folder)] = true
	}
	return owned, nil
}

func songFolders(versionDir string) ([]string, error) {
	entries, err := os.ReadDir(versionDir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var folders []string
	for _, entry := range entries {
		if entry.IsDir() {
			folders = append(folders, entry.Name())
		}
	}
	return folders, nil
}

func packPath(chartsDir, version string) string {
	return filepath.Join(chartsDir, outputDirName, version+".adx")
}

func songKey(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, "'", "_"))
}

func localName(name string) (string, error) {
	local := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*'`, r) {
			return '_'
		}
		return r
	}, name)
	local = strings.TrimRight(strings.TrimSpace(local), ". ")
	if local == "" || !filepath.IsLocal(local) {
		return "", fmt.Errorf("%q cannot be used as a folder name", name)
	}
	return local, nil
}
