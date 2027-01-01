package catalog

import (
	"fmt"
	"slices"

	"github.com/yoru0/maidata/internal/chart"
	"github.com/yoru0/maidata/internal/drive"
	"github.com/yoru0/maidata/internal/ops"
)

type Input int

const (
	InputNone Input = iota
	InputLevel
	InputFolder
	InputVersions
)

const (
	generalWarning = "This deletes files or data in the charts folder."
	cannotUndo     = " You cannot undo it here."
)

type Request struct {
	ChartsDir string
	Minimum   chart.Level
	Client    ops.SongClient
	Packs     []drive.File
	Versions  []drive.File
	Options   ops.AddOptions
	Plan      *ops.AddPlan
}

type Operation struct {
	Title       string
	Description string
	Input       Input
	Browse      bool
	Warning     func(minimum chart.Level) string
	Steps       func(request Request) []ops.Step
	Next        func(request Request) []ops.Step
}

func Operations(fetch ops.FetchConstants) []Operation {
	return []Operation{
		{
			Title:       "Add new songs",
			Description: "download missing songs from google drive, clean them, and pack them",
			Input:       InputVersions,
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.CheckNewSongs(r.ChartsDir, r.Client, r.Versions, r.Options, r.Plan)}
			},
			Next: func(r Request) []ops.Step {
				return ops.AddNewSongs(r.Plan, r.Client, r.Options, fetch)
			},
		},
		{
			Title:       "Download and extract maidata",
			Description: "download .adx packs from google drive and unpack them",
			Input:       InputFolder,
			Steps: func(r Request) []ops.Step {
				return ops.Download(r.ChartsDir, r.Client, r.Packs, true)
			},
		},
		{
			Title:       "Clean maidata",
			Description: "filter songs, delete .mp4, remove demo seek, strip slots, add constants",
			Input:       InputLevel,
			Warning: func(minimum chart.Level) string {
				return fmt.Sprintf("This deletes songs, difficulty slots below %s, and all .mp4 files, then edits the remaining songs.", minimum)
			},
			Steps: func(r Request) []ops.Step {
				return ops.Clean(r.ChartsDir, r.Minimum, fetch)
			},
		},
		{
			Title:       "Download maidata",
			Description: "download .adx packs from google drive",
			Input:       InputFolder,
			Steps: func(r Request) []ops.Step {
				return ops.Download(r.ChartsDir, r.Client, r.Packs, false)
			},
		},
		{
			Title:       "Extract maidata",
			Description: "unpack .adx/.zip archives in the charts folder",
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.ExtractArchives(r.ChartsDir)}
			},
		},
		{
			Title:       "Convert to .adx",
			Description: "pack each version folder into charts/output",
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.PackFolders(r.ChartsDir)}
			},
		},
		{
			Title:       "Filter songs",
			Description: "delete song folders below a minimum level",
			Input:       InputLevel,
			Warning: func(minimum chart.Level) string {
				return fmt.Sprintf("This deletes every song whose highest level is below %s.", minimum)
			},
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.FilterSongs(r.ChartsDir, r.Minimum)}
			},
		},
		{
			Title:       "Delete .mp4",
			Description: "remove background-video files",
			Warning: func(chart.Level) string {
				return "This deletes every .mp4 file."
			},
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.DeleteMP4(r.ChartsDir)}
			},
		},
		{
			Title:       "Remove demo seek",
			Description: "strip &demo_seek / &demo_len preview markers",
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.RemoveDemoSeek(r.ChartsDir)}
			},
		},
		{
			Title:       "Strip diff slots",
			Description: "drop difficulty slots below a minimum level",
			Input:       InputLevel,
			Warning: func(minimum chart.Level) string {
				return fmt.Sprintf("This deletes every difficulty slot below %s.", minimum)
			},
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.StripSlots(r.ChartsDir, r.Minimum)}
			},
		},
		{
			Title:       "Add constants",
			Description: "prefix &artist with internal level constants from zetaraku",
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.AddConstants(r.ChartsDir, fetch)}
			},
		},
		{
			Title:       "Validate maidata",
			Description: "check every maidata.txt parses and is well-formed",
			Steps: func(r Request) []ops.Step {
				return []ops.Step{ops.Validate(r.ChartsDir)}
			},
		},
		{
			Title:       "Browse / list",
			Description: "view the songs in the library",
			Browse:      true,
		},
	}
}

func (o Operation) Confirmation(request Request) (warning string, needed bool) {
	if o.Steps == nil || !slices.ContainsFunc(o.Steps(request), func(step ops.Step) bool { return step.Deletes }) {
		return "", false
	}
	if o.Warning != nil {
		warning = o.Warning(request.Minimum)
	}
	if warning == "" {
		warning = generalWarning
	}
	return warning + cannotUndo, true
}
