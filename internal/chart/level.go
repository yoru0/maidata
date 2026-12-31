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

func ParseLevel(s string) (Level, error) {
	s = foldFullWidth(strings.TrimSpace(s))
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

func foldFullWidth(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		if r == '＋' {
			return '+'
		}
		return r
	}, s)
}
