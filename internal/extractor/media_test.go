package extractor

import (
	"io"
	"log/slog"
	"strings"
	"testing"
)

func TestExtractMediaTitleYear(t *testing.T) {
	l := slog.New(slog.NewTextHandler(io.Discard, nil))
	tests := []struct {
		name, title, year, edition string
	}{
		// Bracketed year ends the title even when unknown words follow it
		{"Deadpool 2 (2018) Super Duper Cut 1080p 10bit Bluray x265 HEVC [Org BD 5.1 Hindi + DD 5.1 English] MSubs ~ TombDoc.mkv", "DEADPOOL 2", "2018", "SuperDuperCut"},
		{"X-Men - Days of Future Past (2014) Rogue Cut 1080p 10bit Bluray x265 HEVC ~ TombDoc.mkv", "X MEN DAYS OF FUTURE PAST", "2014", ""},
		{"The Wolverine (2013) Unleashed Extended 1080p 10bit Bluray x265 HEVC ~ TombDoc.mkv", "THE WOLVERINE", "2013", "Extended"},
		// Year followed by an ambiguous word must not be lost
		{"The.Town.2010.EXTENDED.1080p.BluRay.x264.mp4", "THE TOWN", "2010", "Extended"},
		{"Casino.Royale.2006.PROPER.1080p.BluRay.H264.AAC-LAMA.mp4", "CASINO ROYALE", "2006", ""},
		// Numeric titles still work
		{"Blade Runner 2049 (2017) 1080p.mkv", "BLADE RUNNER 2049", "2017", ""},
		{"Blade.Runner.2049.2017.1080p.mkv", "BLADE RUNNER 2049", "2017", ""},
	}
	for _, tt := range tests {
		m := ExtractMedia(tt.name, l)
		if got := strings.Join(m.Title, " "); got != tt.title {
			t.Errorf("%s: title = %q, want %q", tt.name, got, tt.title)
		}
		if got := m.YearString(); got != tt.year {
			t.Errorf("%s: year = %q, want %q", tt.name, got, tt.year)
		}
		if m.Edition != tt.edition {
			t.Errorf("%s: edition = %q, want %q", tt.name, m.Edition, tt.edition)
		}
	}
}
