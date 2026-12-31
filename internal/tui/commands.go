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
	"github.com/yoru0/maidata/internal/pipeline"
	"github.com/yoru0/maidata/internal/zetaraku"
)

type loadedMsg struct {
	request int
	packs   []drive.File
	songs   []library.Song
	err     error
}

func stepsFor(a action, chartsDir string, minimum chart.Level) []pipeline.Step {
	switch a {
	case actionClean:
		return pipeline.Clean(chartsDir, minimum, fetchConstants)
	case actionExtract:
		return []pipeline.Step{pipeline.Extract(chartsDir)}
	case actionPack:
		return []pipeline.Step{pipeline.Pack(chartsDir)}
	case actionFilter:
		return []pipeline.Step{pipeline.FilterSongs(chartsDir, minimum)}
	case actionDeleteMP4:
		return []pipeline.Step{pipeline.DeleteMP4(chartsDir)}
	case actionDemoSeek:
		return []pipeline.Step{pipeline.RemoveDemoSeek(chartsDir)}
	case actionStrip:
		return []pipeline.Step{pipeline.StripSlots(chartsDir, minimum)}
	case actionConstants:
		return []pipeline.Step{pipeline.AddConstants(chartsDir, fetchConstants)}
	case actionValidate:
		return []pipeline.Step{pipeline.Validate(chartsDir)}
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
