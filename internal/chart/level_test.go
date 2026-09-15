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
	
}