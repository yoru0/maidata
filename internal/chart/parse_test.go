package chart

import "testing"

const sample = "&title=Example Song\r\n" +
	"&artist=Some Artist\r\n" +
	"&custom=a=b & c\r\n" +
	"\r\n" +
	"&lv_4=12+\r\n" +
	"&inote_4=(140){1},\r\n1,2,\r\nE\r\n" +
	"&lv_5=14"

func mustParse(t *testing.T, input string) *Chart {
	t.Helper()
	c, err := Parse([]byte(input))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return c
}

func TestParseFields(t *testing.T) {
	c := mustParse(t, "\ufeff"+sample)

	tests := []struct {
		key  string
		want string
	}{
		{"title", "Example Song"},
		{"artist", "Some Artist"},
		{"custom", "a=b & c"},
		{"lv_4", "12+"},
		{"inote_4", "(140){1},\r\n1,2,\r\nE"},
		{"lv_5", "14"},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			got, ok := c.Get(tt.key)
			if !ok || got != tt.want {
				t.Errorf("Get(%q) = %q, %t, want %q, true", tt.key, got, ok, tt.want)
			}
		})
	}

	slots := c.GetSlots()
	if len(slots) != 2 || slots[0].Number != 4 || slots[1].Number != 5 {
		t.Errorf("GetSlots() = %v, want slots 4 and 5", slots)
	}
}

func TestParseRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"CRLF without final newline", sample},
		{"BOM", "\ufeff" + sample},
		{"LF", "&title=A\n&artist=B\n"},
		{"mixed line endings", "&title=A\r\n&artist=B\n&lv_1=5\r\n"},
		{"trailing blank lines", "&title=A\n\n\n"},
		{"text before first field", "note\r\n\r\n&title=A"},
		{"empty value", "&title=\r\n&artist="},
		{"duplicate keys", "&title=A\n&title=B\n"},
		{"ampersand line without equals", "&inote_1=1,\n&oops\nE\n"},
		{"trailing spaces", "&title=A  \r\n&artist= B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := string(mustParse(t, tt.input).Bytes()); got != tt.input {
				t.Errorf("round trip:\n got %q\nwant %q", got, tt.input)
			}
		})
	}
}

func TestParseWithoutFields(t *testing.T) {
	for _, input := range []string{"", "\ufeff", "\r\n", "plain text\n", "title=A"} {
		t.Run(input, func(t *testing.T) {
			if _, err := Parse([]byte(input)); err == nil {
				t.Errorf("Parse(%q): should fail", input)
			}
		})
	}
}

func TestSetChangesOnlyItsField(t *testing.T) {
	tests := []struct {
		name  string
		input string
		key   string
		value string
		want  string
	}{
		{"replace", "\ufeff&title=A\r\n&artist=B\r\n\r\n&x=1", "artist", "[14.2] B", "\ufeff&title=A\r\n&artist=[14.2] B\r\n\r\n&x=1"},
		{"append after final newline", "&title=A\r\n", "artist", "B", "&title=A\r\n&artist=B\r\n"},
		{"append without final newline", "&title=A\r\n&x=1", "artist", "B", "&title=A\r\n&x=1\r\n&artist=B"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := mustParse(t, tt.input)
			c.Set(tt.key, tt.value)
			if got := string(c.Bytes()); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestSetOnEmptyChart(t *testing.T) {
	var c Chart
	c.Set("title", "A")
	c.Set("artist", "B")
	if got, want := string(c.Bytes()), "&title=A\n&artist=B"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
