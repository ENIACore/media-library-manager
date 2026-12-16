package extractor

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

func TestFilterWebsiteOnlyFiles(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	dir := t.TempDir()

	tests := []struct {
		name     string
		filtered bool
	}{
		{"RARBG.com.mp4", true},
		{"YTS.MX.mp4", true},
		{"AhaShare.com.mkv", true},
		{"Rocky.1976.1080p.BluRay.H264.AAC-RARBG.mp4", false},
		{"Rocky.III.1982.1080p.BluRay.H264.AAC-RARBG.srt", false},
		{"www.YTS.MX.Rocky.IV.1985.1080p.mp4", false},
		{"1917.2019.mp4", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, tt.name)
			if err := os.WriteFile(path, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if got := Filter(path, logger); got != tt.filtered {
				t.Errorf("Filter(%q) = %v, want %v", tt.name, got, tt.filtered)
			}
		})
	}
}

func TestFilterKeepsWebsiteNamedDir(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	path := filepath.Join(t.TempDir(), "RARBG.com")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	if Filter(path, logger) {
		t.Errorf("Filter(%q) = true, want false for directory", path)
	}
}
