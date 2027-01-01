package catalog

import (
	"testing"

	"github.com/yoru0/maidata/internal/ops"
)

func TestAddOptions(t *testing.T) {
	all := ops.AddOptions{RemoveSongs: true, RemoveSlots: true, DeleteMP4: true, RemoveDemoSeek: true, AddConstants: true, Pack: true}
	var everything []int
	for i := range AddChoices() {
		everything = append(everything, i)
	}
	tests := []struct {
		name       string
		picked     []int
		want       ops.AddOptions
		needsLevel bool
	}{
		{"all", everything, all, true},
		{"none", nil, ops.AddOptions{}, false},
		{"songs", []int{0}, ops.AddOptions{RemoveSongs: true}, true},
		{"slots", []int{1}, ops.AddOptions{RemoveSlots: true}, true},
		{"videos", []int{2}, ops.AddOptions{DeleteMP4: true}, false},
		{"preview markers", []int{3}, ops.AddOptions{RemoveDemoSeek: true}, false},
		{"exact level", []int{4}, ops.AddOptions{AddConstants: true}, false},
		{"pack", []int{5}, ops.AddOptions{Pack: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AddOptions(tt.picked)
			if got != tt.want || got.NeedsLevel() != tt.needsLevel {
				t.Errorf("AddOptions() = %+v, needs level %t, want %+v, %t", got, got.NeedsLevel(), tt.want, tt.needsLevel)
			}
		})
	}
}
