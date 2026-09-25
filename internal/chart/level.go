package chart

import (
	"fmt"
	"strconv"
	"strings"
)

type Level struct {
	Base int
	Plus bool
}

const plusThreshold = 0.6

// ParseLevel returns a Level from a string representation, e.g. "13+" or "14".
func ParseLevel(s string) (Level, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return Level{}, fmt.Errorf("parse level: empty string")
	}
	plus := strings.HasSuffix(s, "+")
	num := strings.TrimSuffix(s, "+")
	base, err := strconv.Atoi(num)
	if err != nil {
		return Level{}, fmt.Errorf("parse level %q: %w", s, err)
	}
	if base < 1 || base > 15 {
		return Level{}, fmt.Errorf("parse level %q: base %d out of range (1-15)", s, base)
	}

	return Level{Base: base, Plus: plus}, nil
}

// LevelFromConstant returns a Level from a constant value, e.g. 13.6 or 14.0.
func LevelFromConstant(c float64) Level {
	base := int(c)
	plus := c - float64(base)

	return Level{Base: base, Plus: plus >= plusThreshold-1e-9}
}

func (l Level) Value() float64 {
	value := float64(l.Base)
	if l.Plus {
		value += plusThreshold
	}

	return value
}

func (l Level) Atleast(min Level) bool {
	return l.Value() >= min.Value()
}

func (l Level) String() string {
	if l.Plus {
		return strconv.Itoa(l.Base) + "+"
	}

	return strconv.Itoa(l.Base)
}
