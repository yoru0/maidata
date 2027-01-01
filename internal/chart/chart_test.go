package chart

import (
	"slices"
	"testing"
)

func TestDeleteRemovesOnlyItsField(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		key     string
		want    string
		removed bool
	}{
		{"middle", "&title=A\r\n&demo_seek=1\r\n\r\n&x=1", "demo_seek", "&title=A\r\n&x=1", true},
		{"multi-line value", "&title=A\n&inote_1=1,\n2,\nE\n&x=1\n", "inote_1", "&title=A\n&x=1\n", true},
		{"duplicates", "&a=1\n&b=2\n&a=3\n", "a", "&b=2\n", true},
		{"absent", "&title=A\r\n", "demo_seek", "&title=A\r\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := mustParse(t, tt.input)
			if got := c.Delete(tt.key); got != tt.removed {
				t.Errorf("Delete(%q) = %t, want %t", tt.key, got, tt.removed)
			}
			if got := string(c.Bytes()); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestDeleteSlot(t *testing.T) {
	c := mustParse(t, "&title=A\n&lv_4=12\n&lv_5=14\n&des_4=X\n&inote_4=1,\nE\n&inote_5=2,\nE\n")
	c.DeleteSlot(4)
	if got, want := string(c.Bytes()), "&title=A\n&lv_5=14\n&inote_5=2,\nE\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestGetMaxLevel(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		want   string
		wantOK bool
	}{
		{"plus beats base", "&lv_4=13+\n&lv_5=13\n", "13+", true},
		{"compares as numbers", "&lv_1=9\n&lv_2=10\n", "10", true},
		{"ignores unreadable", "&lv_4=12\n&lv_7=宴\n", "12", true},
		{"none readable", "&lv_7=宴\n", "0", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := mustParse(t, tt.input).GetMaxLevel()
			if got.String() != tt.want || ok != tt.wantOK {
				t.Errorf("GetMaxLevel() = %s, %t, want %s, %t", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestGetUnreadableSlots(t *testing.T) {
	c := mustParse(t, "&lv_1=0\n&lv_2=\n&lv_4=12+\n&lv_7=宴\n")
	if got, want := c.GetUnreadableSlots(), []int{1, 7}; !slices.Equal(got, want) {
		t.Errorf("GetUnreadableSlots() = %v, want %v", got, want)
	}
}

func TestParseLevelFullWidth(t *testing.T) {
	got, err := ParseLevel("１３＋")
	if err != nil || got.String() != "13+" {
		t.Errorf("ParseLevel = %s, %v, want 13+", got, err)
	}
}

func TestIsUtage(t *testing.T) {
	tests := []struct {
		name string
		data string
		want bool
	}{
		{"kanji in slot 7", "&lv_5=\n&lv_7=宴\n", true},
		{"number in slot 7", "&lv_7=14\n", true},
		{"slot 7 and a normal slot", "&lv_5=14\n&lv_7=宴\n", false},
		{"kanji in a normal slot", "&lv_5=宴\n", false},
		{"empty slot 7", "&lv_7=\n", false},
		{"no levels", "&title=A\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustParse(t, tt.data).IsUtage(); got != tt.want {
				t.Errorf("IsUtage() = %v, want %v", got, tt.want)
			}
		})
	}
}
