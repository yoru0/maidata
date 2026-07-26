package zetaraku

type Sheet struct {
	Type               string  `json:"type"`               // "std" or "dx"
	Difficulty         string  `json:"difficulty"`         // "basic" ... "remaster"
	Level              string  `json:"level"`              // display level, e.g. "14+"
	LevelValue         float64 `json:"levelValue"`         // display level value, e.g. 14.3
	InternalLevelValue float64 `json:"internalLevelValue"` // constant, e.g 14.3
}

type Song struct {
	Title  string  `json:"title"`
	Sheets []Sheet `json:"sheets"`
}
