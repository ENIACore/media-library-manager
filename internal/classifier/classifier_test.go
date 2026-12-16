package classifier

import (
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/ENIACore/media_library_manager/internal/metadata"
)

var testLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func intPtr(i int) *int { return &i }

func dir(name string, children ...*metadata.Entry) *metadata.Entry {
	e := &metadata.Entry{FileInfo: metadata.FileInfo{SourcePath: name, IsDir: true}}
	for _, c := range children {
		addChild(e, c)
	}
	return e
}

func addChild(parent, child *metadata.Entry) {
	child.Parent = parent
	child.FileInfo.SourcePath = filepath.Join(parent.FileInfo.SourcePath, child.FileInfo.SourcePath)
	parent.Children = append(parent.Children, child)
	setDepth(child, parent.Depth+1)
}

func setDepth(e *metadata.Entry, depth int) {
	e.Depth = depth
	for _, c := range e.Children {
		setDepth(c, depth+1)
	}
}

func video(name string, year int) *metadata.Entry {
	return &metadata.Entry{
		FileInfo:  metadata.FileInfo{SourcePath: name, Ext: "MKV", ContentType: metadata.Video},
		MediaInfo: metadata.MediaInfo{Year: intPtr(year)},
	}
}

func subtitle(name string) *metadata.Entry {
	return &metadata.Entry{FileInfo: metadata.FileInfo{SourcePath: name, Ext: "SRT", ContentType: metadata.Subtitle}}
}

func TestClassifyCollectionOfLooseMovieFiles(t *testing.T) {
	root := dir("Back To The Future Trilogy 1985,1989,1990 Remastered 1080p BluRay HEVC x265 5.1 BONE",
		video("Back To The Future 1985 Remastered 1080p BluRay HEVC x265 5.1 BONE.mkv", 1985),
		video("Back To The Future Part II 1989 Remastered 1080p BluRay HEVC x265 5.1 BONE.mkv", 1989),
		video("Back To The Future Part III 1990 Remastered 1080p BluRay HEVC x265 5.1 BONE.mkv", 1990),
	)

	if err := Classify(root, testLogger); err != nil {
		t.Fatalf("Classify returned error: %v", err)
	}
	if root.Role != metadata.CollectionDir {
		t.Fatalf("root role = %v, want %v", root.Role, metadata.CollectionDir)
	}
	for _, c := range root.Children {
		if c.Role != metadata.MovieFile {
			t.Errorf("child %v role = %v, want %v", c.Source(), c.Role, metadata.MovieFile)
		}
	}
}

func TestClassifyCollectionOfMovieDirs(t *testing.T) {
	root := dir("Collection",
		dir("Movie A 2001", video("Movie A 2001.mkv", 2001), subtitle("Movie A 2001.en.srt")),
		dir("Movie B 2003", video("Movie B 2003.mkv", 2003)),
		video("Movie C 2005.mkv", 2005),
	)

	if err := Classify(root, testLogger); err != nil {
		t.Fatalf("Classify returned error: %v", err)
	}
	if root.Role != metadata.CollectionDir {
		t.Fatalf("root role = %v, want %v", root.Role, metadata.CollectionDir)
	}
	want := []metadata.EntryRole{metadata.MovieDir, metadata.MovieDir, metadata.MovieFile}
	for i, c := range root.Children {
		if c.Role != want[i] {
			t.Errorf("child %v role = %v, want %v", c.Source(), c.Role, want[i])
		}
	}
}

func TestClassifySingleMovieDirIsNotCollection(t *testing.T) {
	root := dir("Movie A 2001", video("Movie A 2001.mkv", 2001), subtitle("Movie A 2001.en.srt"))

	if err := Classify(root, testLogger); err != nil {
		t.Fatalf("Classify returned error: %v", err)
	}
	if root.Role != metadata.MovieDir {
		t.Fatalf("root role = %v, want %v", root.Role, metadata.MovieDir)
	}
}

func TestClassifyCollectionRejections(t *testing.T) {
	tests := map[string]*metadata.Entry{
		"loose subtitle at collection level": dir("Collection",
			video("Movie A 2001.mkv", 2001),
			video("Movie B 2003.mkv", 2003),
			subtitle("Movie A 2001.en.srt"),
		),
		"loose bonus at collection level": dir("Collection",
			video("Movie A 2001.mkv", 2001),
			video("Movie B 2003.mkv", 2003),
			func() *metadata.Entry { e := video("Featurette.mkv", 2003); e.MediaInfo.Bonus = "BONUS"; return e }(),
		),
		"episode marker on child": dir("Collection",
			video("Movie A 2001.mkv", 2001),
			func() *metadata.Entry { e := video("Show S01E02.mkv", 2003); e.MediaInfo.Season = intPtr(1); e.MediaInfo.Episode = intPtr(2); return e }(),
		),
		"season marker on root": func() *metadata.Entry {
			e := dir("Show S01", video("Movie A 2001.mkv", 2001), video("Movie B 2003.mkv", 2003))
			e.MediaInfo.Season = intPtr(1)
			return e
		}(),
	}

	for name, root := range tests {
		t.Run(name, func(t *testing.T) {
			err := Classify(root, testLogger)
			if root.Role == metadata.CollectionDir {
				t.Fatalf("root classified as %v, want rejection", root.Role)
			}
			if err == nil && name != "season marker on root" {
				t.Fatalf("Classify returned nil error, root role %v", root.Role)
			}
		})
	}
}

func TestClassifyNestedCollectionNotAllowed(t *testing.T) {
	inner := dir("Inner", video("Movie A 2001.mkv", 2001), video("Movie B 2003.mkv", 2003))
	root := dir("Outer", inner, video("Movie C 2005.mkv", 2005))

	_ = Classify(root, testLogger)
	if root.Role == metadata.CollectionDir || inner.Role == metadata.CollectionDir {
		t.Fatalf("nested collection should not classify: outer=%v inner=%v", root.Role, inner.Role)
	}
}
