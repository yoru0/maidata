package tui

import "github.com/yoru0/maidata/internal/catalog"

type menuItem struct {
	operation catalog.Operation
}

func (i menuItem) Title() string       { return i.operation.Title }
func (i menuItem) Description() string { return i.operation.Description }
func (i menuItem) FilterValue() string { return i.operation.Title }
