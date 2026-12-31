package tui

import (
	"fmt"
	"strings"

	"github.com/yoru0/maidata/internal/drive"
)

const (
	pickerPageSize    = 15
	pickerChromeLines = 4
)

type picker struct {
	files   []drive.File
	cursor  int
	offset  int
	rows    int
	checked map[int]bool
}

func newPicker(files []drive.File, height int) picker {
	return picker{files: files, checked: make(map[int]bool)}.resize(height)
}

func (p picker) handleKey(key string) (next picker, confirmed, canceled bool) {
	switch key {
	case "up", "k":
		p.cursor = max(p.cursor-1, 0)
	case "down", "j":
		p.cursor = min(p.cursor+1, len(p.files)-1)
	case "space":
		p.checked[p.cursor] = !p.checked[p.cursor]
	case "a":
		check := len(p.selected()) < len(p.files)
		for i := range p.files {
			p.checked[i] = check
		}
	case "enter":
		return p, len(p.selected()) > 0, false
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

func (p picker) selected() []drive.File {
	var files []drive.File
	for i, file := range p.files {
		if p.checked[i] {
			files = append(files, file)
		}
	}
	return files
}

func (p picker) view() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render("Pick packs to download") + "\n\n")
	for i := p.offset; i < min(p.offset+p.rows, len(p.files)); i++ {
		cursor, box := "  ", "[ ]"
		if i == p.cursor {
			cursor = cursorStyle.Render("> ")
		}
		if p.checked[i] {
			box = successStyle.Render("[x]")
		}
		size := helpStyle.Render(fmt.Sprintf("%d MB", p.files[i].ByteSize()/1_000_000))
		fmt.Fprintf(&b, "%s%s %s  %s\n", cursor, box, p.files[i].Name, size)
	}
	b.WriteString("\n" + helpStyle.Render(fmt.Sprintf(
		"%d/%d selected · space select · a all · enter download · esc back", len(p.selected()), len(p.files))))
	return b.String()
}
