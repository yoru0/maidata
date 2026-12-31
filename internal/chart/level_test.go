package chart

import "testing"

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{"9", "9", false},
		{"12+", "12+", false},
		{" 13 ", "13", false},
		{"15", "15", false},
		{"", "", true},
		{"abc", "", true},
		{"0", "", true},
		{"16", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseLevel(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseLevel(%q): should fail", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseLevel(%q): %v", tt.input, err)
			}
			if got.String() != tt.want {
				t.Errorf("ParseLevel(%q): %s, want %s", tt.input, got, tt.want)
			}
		})
	}
}

func TestLevelOrdering(t *testing.T) {
	tests := []struct {
		level Level
		min   Level
		want  bool
	}{
		{Level{Base: 12, Plus: true}, Level{Base: 12}, true},
		{Level{Base: 12}, Level{Base: 12, Plus: true}, false},
		{Level{Base: 12, Plus: true}, Level{Base: 13}, false},
		{Level{Base: 13}, Level{Base: 12, Plus: true}, true},
		{Level{Base: 14}, Level{Base: 14}, true},
	}

	for _, tt := range tests {
		t.Run(tt.level.String()+" at least "+tt.min.String(), func(t *testing.T) {
			if got := tt.level.Atleast(tt.min); got != tt.want {
				t.Errorf("got %t, want %t", got, tt.want)
			}
		})
	}
}

func TestLevelFromConstant(t *testing.T) {
	tests := []struct {
		constant float64
		want     string
	}{
		{12.0, "12"},
		{12.5, "12"},
		{12.6, "12+"},
		{12.9, "12+"},
		{13.0, "13"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := LevelFromConstant(tt.constant).String(); got != tt.want {
				t.Errorf("LevelFromConstant(%.1f): %s, want %s", tt.constant, got, tt.want)
			}
		})
	}
}
