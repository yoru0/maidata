package zetaraku

import (
	"strings"

	"github.com/yoru0/maidata/internal/chart"
)

type DB struct {
	byTitle map[string][]Sheet
}

func NewDB(songs []Song) *DB {
	db := &DB{byTitle: make(map[string][]Sheet, len(songs))}
	for _, song := range songs {
		key := normalizeTitle(song.Title)
		db.byTitle[key] = append(db.byTitle[key], song.Sheets...)
	}
	return db
}

func (db *DB) Constant(title string, level chart.Level) (float64, bool) {
	sheets, ok := db.byTitle[normalizeTitle(title)]
	if !ok {
		return 0, false
	}

	best := 0.0
	want := level.String()
	found := false
	for _, sheet := range sheets {
		if sheet.Level != want {
			continue
		}
		c := sheet.InternalLevelValue
		if c == 0 {
			c = sheet.LevelValue
		}
		if c > best {
			best = c
			found = true
		}
	}

	return best, found
}

func normalizeTitle(title string) string {
	return strings.Join(strings.Fields(title), " ")
}
