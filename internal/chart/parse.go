package chart

import (
	"errors"
	"strings"
)

const utf8BOM = "\ufeff"

func Parse(data []byte) (*Chart, error) {
	text, bom := strings.CutPrefix(string(data), utf8BOM)
	c := &Chart{bom: bom, newline: detectNewline(text)}

	var preamble strings.Builder
	var value strings.Builder
	key := ""
	flush := func() {
		if key == "" {
			return
		}
		raw := value.String()
		trimmed := strings.TrimRight(raw, "\r\n")
		c.fields = append(c.fields, Field{Key: key, Value: trimmed, end: raw[len(trimmed):]})
		value.Reset()
	}

	for line := range strings.Lines(text) {
		if k, v, ok := cutField(line); ok {
			flush()
			key = k
			value.WriteString(v)
			continue
		}
		if key == "" {
			preamble.WriteString(line)
			continue
		}
		value.WriteString(line)
	}
	flush()

	if len(c.fields) == 0 {
		return nil, errors.New("parse maidata: no &key=value fields found")
	}
	c.preamble = preamble.String()
	return c, nil
}

func (c *Chart) Bytes() []byte {
	var b strings.Builder
	if c.bom {
		b.WriteString(utf8BOM)
	}
	b.WriteString(c.preamble)
	for _, f := range c.fields {
		b.WriteString("&" + f.Key + "=" + f.Value + f.end)
	}
	return []byte(b.String())
}

func cutField(line string) (key, value string, ok bool) {
	rest, ok := strings.CutPrefix(line, "&")
	if !ok {
		return "", "", false
	}
	key, value, ok = strings.Cut(rest, "=")
	return key, value, ok && key != ""
}

func detectNewline(text string) string {
	if i := strings.IndexByte(text, '\n'); i > 0 && text[i-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}
