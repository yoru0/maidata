package tui

type action int

const (
	actionNone action = iota
	actionDownloadExtract
	actionClean
	actionDownload
	actionExtract
	actionPack
	actionFilter
	actionDeleteMP4
	actionDemoSeek
	actionStrip
	actionConstants
	actionValidate
	actionBrowse
)

func (a action) needsLevel() bool {
	switch a {
	case actionClean, actionFilter, actionStrip:
		return true
	}
	return false
}

func (a action) deletes() bool {
	switch a {
	case actionClean, actionFilter, actionDeleteMP4, actionStrip:
		return true
	}
	return false
}

func (a action) needsDrive() bool {
	switch a {
	case actionDownload, actionDownloadExtract:
		return true
	}
	return false
}
