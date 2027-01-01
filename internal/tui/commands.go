package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/archive"
	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/library"
	"github.com/yoru0/maidata/internal/ops"
	"github.com/yoru0/maidata/internal/zetaraku"
)

type loadedMsg struct {
	request int
	packs   []drive.File
	songs   []library.Song
	err     error
}

func stepsFor(a action, chartsDir string, minimum chart.Level) []ops.Step {
	switch a {
	case actionClean:
		return ops.Clean(chartsDir, minimum, fetchConstants)
	case actionExtract:
		return []ops.Step{ops.ExtractArchives(chartsDir)}
	case actionPack:
		return []ops.Step{ops.PackFolders(chartsDir)}
	case actionFilter:
		return []ops.Step{ops.FilterSongs(chartsDir, minimum)}
	case actionDeleteMP4:
		return []ops.Step{ops.DeleteMP4(chartsDir)}
	case actionDemoSeek:
		return []ops.Step{ops.RemoveDemoSeek(chartsDir)}
	case actionStrip:
		return []ops.Step{ops.StripSlots(chartsDir, minimum)}
	case actionConstants:
		return []ops.Step{ops.AddConstants(chartsDir, fetchConstants)}
	case actionValidate:
		return []ops.Step{ops.Validate(chartsDir)}
	}
	return nil
}

func fetchConstants(ctx context.Context) (ops.ConstantSource, error) {
	db, err := zetaraku.NewClient("").Fetch(ctx)
	if err != nil {
		return nil, err
	}
	return db, nil
}

func listPacks(request int, client *drive.Client, folderID string) tea.Cmd {
	return func() tea.Msg {
		files, err := client.ListFolder(context.Background(), folderID)
		if err != nil {
			return loadedMsg{request: request, err: err}
		}
		packs := onlyArchives(files)
		if len(packs) == 0 {
			err = fmt.Errorf("drive folder %s has no .adx or .zip files", folderID)
		}
		return loadedMsg{request: request, packs: packs, err: err}
	}
}

func scanLibrary(request int, chartsDir string) tea.Cmd {
	return func() tea.Msg {
		songs, err := library.Scan(chartsDir)
		return loadedMsg{request: request, songs: songs, err: err}
	}
}

func onlyArchives(files []drive.File) []drive.File {
	var packs []drive.File
	for _, file := range files {
		if archive.IsArchive(file.Name) {
			packs = append(packs, file)
		}
	}
	return packs
}
