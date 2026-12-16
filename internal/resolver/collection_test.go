package resolver

import (
	"path/filepath"
	"testing"

	"github.com/ENIACore/media_library_manager/internal/config"
	"github.com/ENIACore/media_library_manager/internal/metadata"
)

func TestResolveCollectionDirGivesEachMovieItsOwnDir(t *testing.T) {
	year := func(y int) *int { return &y }
	movie := func(title []string, y, id int) *metadata.Entry {
		return &metadata.Entry{
			Depth:     1,
			Role:      metadata.MovieFile,
			FileInfo:  metadata.FileInfo{SourcePath: "/dl/c/" + title[0] + ".mkv", Ext: "MKV", ContentType: metadata.Video, Resolution: "1080p"},
			MediaInfo: metadata.MediaInfo{Title: title, Year: year(y), TMDBid: id},
		}
	}
	root := &metadata.Entry{
		Role:     metadata.CollectionDir,
		FileInfo: metadata.FileInfo{SourcePath: "/dl/c", IsDir: true},
		Children: []*metadata.Entry{
			movie([]string{"BACK", "TO", "THE", "FUTURE"}, 1985, 105),
			movie([]string{"BACK", "TO", "THE", "FUTURE", "PART", "II"}, 1989, 165),
		},
	}
	for _, c := range root.Children {
		c.Parent = root
	}

	cfg := &config.Config{MoviePath: "/movies"}
	if err := Resolve(root, cfg); err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}

	wantDirs := []string{
		"/movies/Back To The Future (1985) [tmdb-105]",
		"/movies/Back To The Future Part II (1989) [tmdb-165]",
	}
	for i, c := range root.Children {
		if got := filepath.Dir(c.FileInfo.DestPath); got != wantDirs[i] {
			t.Errorf("child %d dest dir = %q, want %q (full %q)", i, got, wantDirs[i], c.FileInfo.DestPath)
		}
	}
	if root.FileInfo.DestPath != "" {
		t.Errorf("collection root should have no dest, got %q", root.FileInfo.DestPath)
	}
}
