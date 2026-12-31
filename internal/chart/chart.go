package chart

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxSlots is
const MaxSlots = 9

// Field is a single "&key=value" entry.
type Field struct {
	Key   string
	Value string
	end   string
}

// Chart is a collection of fields on a maidata.txt file.
type Chart struct {
	fields   []Field
	bom      bool
	preamble string
	newline  string
}

// Slot is one difficulty slot: &lv_N / &des_N / &inote_N.
type Slot struct {
	Number int
	Level  Level
}

// Get returns the value of the first field with the given key.
func (c *Chart) Get(key string) (string, bool) {
	for _, f := range c.fields {
		if f.Key == key {
			return f.Value, true
		}
	}
	return "", false
}

// Set replaces the value of the first field with the given key, or adds the
// field at the end if there is none.
func (c *Chart) Set(key, value string) {
	for i := range c.fields {
		if c.fields[i].Key == key {
			c.fields[i].Value = value
			return
		}
	}
	c.appendField(key, value)
}

// GetTitle returns the &title value.
func (c *Chart) GetTitle() string {
	v, _ := c.Get("title")
	return v
}

// GetArtist returns the &artist value.
func (c *Chart) GetArtist() string {
	v, _ := c.Get("artist")
	return v
}

// GetSlots returns all difficulties "&lv_N" in ascending order.
func (c *Chart) GetSlots() []Slot {
	var slots []Slot
	for n := 1; n <= MaxSlots; n++ {
		raw, ok := c.Get(slotKey("lv", n))
		if !ok || strings.TrimSpace(raw) == "" {
			continue
		}
		lv, err := ParseLevel(raw)
		if err != nil {
			continue
		}
		slots = append(slots, Slot{Number: n, Level: lv})
	}
	return slots
}

func (c *Chart) appendField(key, value string) {
	newline := c.newline
	if newline == "" {
		newline = "\n"
	}
	added := Field{Key: key, Value: value}
	if n := len(c.fields); n > 0 {
		if last := &c.fields[n-1]; last.end == "" {
			last.end = newline
		} else {
			added.end = newline
		}
	}
	c.fields = append(c.fields, added)
}

func slotKey(prefix string, n int) string {
	return fmt.Sprintf("%s_%s", prefix, strconv.Itoa(n))
}
