package tui

// browseItem adapts a library song for the browse list.
type browseItem struct {
	title       string
	description string
}

func (i browseItem) Title() string       { return i.title }
func (i browseItem) Description() string { return i.description }
func (i browseItem) FilterValue() string { return i.title }
