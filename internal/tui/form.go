package tui

import (
	"strings"
	"unicode"
)

type formKind int

const (
	formLevel formKind = iota
	formFolder
)

type form struct {
	kind    formKind
	prompt  string
	value   string
	problem string
}

func (f form) handleKey(key string) (next form, submitted, canceled bool) {
	switch key {
	case "enter":
		return f, true, false
	case "esc":
		return f, false, true
	case "backspace":
		if runes := []rune(f.value); len(runes) > 0 {
			f.value = string(runes[:len(runes)-1])
		}
		f.problem = ""
	default:
		if len([]rune(key)) == 1 {
			f = f.insert(key)
		}
	}
	return f, false, false
}

func (f form) insert(text string) form {
	f.value += strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return -1
		}
		return r
	}, text)
	f.problem = ""
	return f
}

func (f form) view() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(f.prompt) + "\n\n> " + f.value + cursorStyle.Render("█") + "\n\n")
	if f.problem != "" {
		b.WriteString(errorStyle.Render(f.problem) + "\n\n")
	}
	b.WriteString(helpStyle.Render("enter confirm · esc back"))
	return b.String()
}
