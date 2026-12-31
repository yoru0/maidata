package zetaraku

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yoru0/maidata/internal/chart"
)

func TestFetch(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr bool
	}{
		{"valid", 200, `{"songs":[{"title":"A","sheets":[{"type":"dx","level":"14","internalLevelValue":14.2}]}]}`, false},
		{"server error", 500, `{}`, true},
		{"broken JSON", 200, `{"songs":`, true},
		{"no songs", 200, `{"songs":[]}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			db, err := NewClient(server.URL).Fetch(context.Background())
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %t", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if c, ok := db.Constant("A", chart.Level{Base: 14}); !ok || c != 14.2 {
				t.Errorf("Constant = %.1f, %t, want 14.2", c, ok)
			}
		})
	}
}

func TestConstant(t *testing.T) {
	sheet := func(kind, level string, constant float64) Sheet {
		return Sheet{Type: kind, Level: level, InternalLevelValue: constant}
	}
	db := NewDB([]Song{
		{Title: "Both", Sheets: []Sheet{sheet("std", "14", 14.1), sheet("dx", "14", 14.4)}},
		{Title: "World's end", Sheets: []Sheet{sheet("std", "14+", 14.7)}},
		{Title: "#民族２ ABC", Sheets: []Sheet{sheet("dx", "14", 14.0)}},
		{Title: "Same", Sheets: []Sheet{sheet("dx", "13", 13.1)}},
		{Title: "SAME", Sheets: []Sheet{sheet("dx", "13", 13.4)}},
		{Title: "Estimate", Sheets: []Sheet{{Type: "dx", Level: "13+", LevelValue: 13.6}}},
	})
	tests := []struct {
		title string
		level string
		want  float64
		ok    bool
	}{
		{"Both", "14", 14.4, true},
		{"Both [ST]", "14", 14.1, true},
		{"Both[DX]", "14", 14.4, true},
		{"World’s  end", "14+", 14.7, true},
		{"World's end [DX]", "14+", 0, false},
		{"＃民族２ ABC", "14", 14.0, true},
		{"Same", "13", 13.1, true},
		{"same", "13", 0, false},
		{"Both", "13", 0, false},
		{"Missing", "14", 0, false},
		{"Estimate", "13+", 13.6, true},
	}
	for _, tt := range tests {
		t.Run(tt.title+" "+tt.level, func(t *testing.T) {
			level, err := chart.ParseLevel(tt.level)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := db.Constant(tt.title, level)
			if got != tt.want || ok != tt.ok {
				t.Errorf("Constant = %.1f, %t, want %.1f, %t", got, ok, tt.want, tt.ok)
			}
		})
	}
}
