package tui

type action int

const (
	actionNone action = iota
	actionDownloadExtract
	actionClean
	actionDownload
	actionExtract
	actionFilter
	actionDeleteMP4
	actionDemoSeek
	actionStrip
	actionConstants
	actionValidate
	actionBrowse
)

// needsLevel returns true if the action requires a level to be specified.
func (a action) needsLevel() bool {
	switch a {
	case actionClean, actionFilter, actionStrip:
		return true
	}
	return false
}

// needsDrive returns true if the action requires a GDrive client to be initialized.
func (a action) needsDrive() bool {
	switch a {
	case actionDownload, actionDownloadExtract:
		return true
	}
	return false
}
