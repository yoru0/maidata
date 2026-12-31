package zetaraku

import (
	"regexp"
	"strings"

	"github.com/yoru0/maidata/internal/chart"
)

type DB struct {
	byTitle map[string][]Sheet
	similar map[string]string
}

var typeSuffix = regexp.MustCompile(`(?i)\s*\[(dx|st|std)\]$`)

func NewDB(songs []Song) *DB {
	db := &DB{
		byTitle: make(map[string][]Sheet, len(songs)),
		similar: make(map[string]string, len(songs)),
	}
	for _, song := range songs {
		title := normalizeTitle(song.Title)
		db.byTitle[title] = append(db.byTitle[title], song.Sheets...)

		key := similarKey(title)
		if other, taken := db.similar[key]; taken && other != title {
			title = ""
		}
		db.similar[key] = title
	}
	return db
}

func (db *DB) Constant(title string, level chart.Level) (float64, bool) {
	sheets, sheetType := db.findSheets(title)
	best := 0.0
	for _, sheet := range sheets {
		if sheet.Level != level.String() || (sheetType != "" && sheet.Type != sheetType) {
			continue
		}
		constant := sheet.InternalLevelValue
		if constant == 0 {
			constant = sheet.LevelValue
		}
		best = max(best, constant)
	}
	return best, best > 0
}

func (db *DB) findSheets(title string) (sheets []Sheet, sheetType string) {
	title = normalizeTitle(title)
	if sheets, ok := db.byTitle[title]; ok {
		return sheets, ""
	}
	if suffix := typeSuffix.FindStringSubmatch(title); suffix != nil {
		title = strings.TrimSuffix(title, suffix[0])
		sheetType = "std"
		if strings.EqualFold(suffix[1], "dx") {
			sheetType = "dx"
		}
	}
	if sheets, ok := db.byTitle[title]; ok {
		return sheets, sheetType
	}
	return db.byTitle[db.similar[similarKey(title)]], sheetType
}

func normalizeTitle(title string) string {
	return strings.Join(strings.Fields(title), " ")
}

func similarKey(title string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		switch {
		case r >= '！' && r <= '～':
			return r - '！' + '!'
		case r == '‘' || r == '’':
			return '\''
		case r == '“' || r == '”':
			return '"'
		}
		return r
	}, title))
}
