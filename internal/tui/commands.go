package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/yoru0/maidata/internal/catalog"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/library"
)

type loadedMsg struct {
	request int
	files   []drive.File
	songs   []library.Song
	err     error
}

func listPacks(request int, client *drive.Client, folderID string) tea.Cmd {
	return func() tea.Msg {
		packs, err := catalog.ListPacks(context.Background(), client, folderID)
		return loadedMsg{request: request, files: packs, err: err}
	}
}

func listVersions(request int, client *drive.Client, folderID string) tea.Cmd {
	return func() tea.Msg {
		versions, err := catalog.ListVersions(context.Background(), client, folderID)
		return loadedMsg{request: request, files: versions, err: err}
	}
}

func scanLibrary(request int, chartsDir string) tea.Cmd {
	return func() tea.Msg {
		songs, err := library.Scan(chartsDir)
		return loadedMsg{request: request, songs: songs, err: err}
	}
}
