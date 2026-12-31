package zetaraku

type Sheet struct {
	Type               string  `json:"type"`
	Difficulty         string  `json:"difficulty"`
	Level              string  `json:"level"`
	LevelValue         float64 `json:"levelValue"`
	InternalLevelValue float64 `json:"internalLevelValue"`
}

type Song struct {
	Title  string  `json:"title"`
	Sheets []Sheet `json:"sheets"`
}
