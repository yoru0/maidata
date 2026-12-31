package tui

type menuItem struct {
	title       string
	description string
	action      action
}

func (i menuItem) Title() string       { return i.title }
func (i menuItem) Description() string { return i.description }
func (i menuItem) FilterValue() string { return i.title }

func menuItems() []menuItem {
	return []menuItem{
		{"Download and extract maidata", "download .adx packs from google drive and unpack them", actionDownloadExtract},
		{"Clean maidata", "filter songs, delete .mp4, remove demo seek, strip slots, add constants", actionClean},
		{"Download maidata", "download .adx packs from google drive", actionDownload},
		{"Extract maidata", "unpack .adx/.zip archives in the charts folder", actionExtract},
		{"Convert to .adx", "pack each version folder into charts/output", actionPack},
		{"Filter songs", "delete song folders below a minimum level", actionFilter},
		{"Delete .mp4", "remove background-video files", actionDeleteMP4},
		{"Remove demo seek", "strip &demo_seek / &demo_len preview markers", actionDemoSeek},
		{"Strip diff slots", "drop difficulty slots below a minimum level", actionStrip},
		{"Add constants", "prefix &artist with internal level constants from zetaraku", actionConstants},
		{"Validate maidata", "check every maidata.txt parses and is well-formed", actionValidate},
		{"Browse / list", "view the songs in the library", actionBrowse},
	}
}
