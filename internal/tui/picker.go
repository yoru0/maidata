package tui

import (
	"fmt"
	"strings"

	"github.com/yoru0/maidata/internal/catalog"
	"github.com/yoru0/maidata/internal/drive"
)

const (
	pickerPageSize    = 15
	pickerChromeLines = 4
)

type pickerItem struct {
	label  string
	detail string
}

type picker struct {
	title   string
	action  string
	items   []pickerItem
	minimum int
	cursor  int
	offset  int
	rows    int
	checked map[int]bool
}

func newPackPicker(files []drive.File, height int) picker {
	items := make([]pickerItem, len(files))
	for i, file := range files {
		items[i] = pickerItem{label: file.Name, detail: fmt.Sprintf("%d MB", file.ByteSize()/1_000_000)}
	}
	return newPicker("Pick packs to download", "download", items, 1, height)
}

func newVersionPicker(versions []drive.File, height int) picker {
	items := make([]pickerItem, len(versions))
	for i, version := range versions {
		items[i] = pickerItem{label: version.Name}
	}
	return newPicker("Pick versions to check", "next", items, 1, height)
}

func newOptionPicker(height int) picker {
	var items []pickerItem
	for _, choice := range catalog.AddChoices() {
		items = append(items, pickerItem{label: choice.Label, detail: choice.Detail})
	}
	p := newPicker("Pick options for the new songs", "check for new songs", items, 0, height)
	for i := range items {
		p.checked[i] = true
	}
	return p
}

func newPicker(title, action string, items []pickerItem, minimum, height int) picker {
	return picker{title: title, action: action, items: items, minimum: minimum, checked: make(map[int]bool)}.resize(height)
}

func (p picker) handleKey(key string) (next picker, confirmed, canceled bool) {
	switch key {
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, len(p.items)-1)
	case "space":
		p.checked[p.cursor] = !p.checked[p.cursor]
	case "a":
		check := len(p.selected()) < len(p.items)
		for i := range p.items {
			p.checked[i] = check
		}
	case "enter":
		return p, len(p.selected()) >= p.minimum, false
	case "esc":
		return p, false, true
	}
	return p.scrollToCursor(), false, false
}

func (p picker) resize(height int) picker {
	p.rows = pickerPageSize
	if height > 0 {
		p.rows = min(pickerPageSize, max(height-pickerChromeLines, 1))
	}
	return p.scrollToCursor()
}

func (p picker) scrollToCursor() picker {
	p.offset = min(p.offset, p.cursor)
	p.offset = max(p.offset, p.cursor-p.rows+1)
	return p
}

func (p picker) selected() []int {
	var indexes []int
	for i := range p.items {
		if p.checked[i] {
			indexes = append(indexes, i)
		}
	}
	return indexes
}

func (p picker) view() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(p.title) + "\n\n")
	for i := p.offset; i < min(p.offset+p.rows, len(p.items)); i++ {
		cursor, box := "  ", "[ ]"
		if i == p.cursor {
			cursor = cursorStyle.Render("> ")
		}
		if p.checked[i] {
			box = successStyle.Render("[x]")
		}
		fmt.Fprintf(&b, "%s%s %s  %s\n", cursor, box, p.items[i].label, helpStyle.Render(p.items[i].detail))
	}
	b.WriteString("\n" + helpStyle.Render(fmt.Sprintf(
		"%d/%d selected · space select · a all · enter %s · esc back", len(p.selected()), len(p.items), p.action)))
	return b.String()
}
