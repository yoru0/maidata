package chart

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	MaxSlots  = 9
	utageSlot = 7
)

type Field struct {
	Key   string
	Value string
	end   string
}

type Chart struct {
	fields   []Field
	bom      bool
	preamble string
	newline  string
}

type Slot struct {
	Number int
	Level  Level
}

func (c *Chart) Get(key string) (string, bool) {
	for _, f := range c.fields {
		if f.Key == key {
			return f.Value, true
		}
	}
	return "", false
}

func (c *Chart) Set(key, value string) {
	for i := range c.fields {
		if c.fields[i].Key == key {
			c.fields[i].Value = value
			return
		}
	}
	c.appendField(key, value)
}

func (c *Chart) Delete(key string) bool {
	before := len(c.fields)
	c.fields = slices.DeleteFunc(c.fields, func(f Field) bool { return f.Key == key })
	return len(c.fields) < before
}

func (c *Chart) DeleteSlot(n int) {
	for _, prefix := range []string{"lv", "des", "inote"} {
		c.Delete(slotKey(prefix, n))
	}
}

func (c *Chart) GetTitle() string {
	v, _ := c.Get("title")
	return v
}

func (c *Chart) GetArtist() string {
	v, _ := c.Get("artist")
	return v
}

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

func (c *Chart) GetUnreadableSlots() []int {
	var slots []int
	for n := 1; n <= MaxSlots; n++ {
		raw, _ := c.Get(slotKey("lv", n))
		if strings.TrimSpace(raw) == "" {
			continue
		}
		if _, err := ParseLevel(raw); err != nil {
			slots = append(slots, n)
		}
	}
	return slots
}

func (c *Chart) IsUtage() bool {
	for n := 1; n <= MaxSlots; n++ {
		raw, _ := c.Get(slotKey("lv", n))
		if hasLevel := strings.TrimSpace(raw) != ""; hasLevel != (n == utageSlot) {
			return false
		}
	}
	return true
}

func (c *Chart) GetMaxLevel() (Level, bool) {
	var highest Level
	slots := c.GetSlots()
	for _, slot := range slots {
		if slot.Level.Value() > highest.Value() {
			highest = slot.Level
		}
	}
	return highest, len(slots) > 0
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
