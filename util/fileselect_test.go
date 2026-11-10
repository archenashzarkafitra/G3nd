package util

import (
	"os"
	"sort"
	"testing"
	"time"
)

type fakeInfo struct {
	name  string
	size  int64
	isDir bool
}

func (f fakeInfo) Name() string       { return f.name }
func (f fakeInfo) Size() int64        { return f.size }
func (f fakeInfo) Mode() os.FileMode  { return 0 }
func (f fakeInfo) ModTime() time.Time { return time.Time{} }
func (f fakeInfo) IsDir() bool        { return f.isDir }
func (f fakeInfo) Sys() interface{}   { return nil }

// TestListFileInfoSortsByName pins the ordering the picker relies on: entries are shown
// in byte order, which is stable across platforms and does not depend on Readdir order.
func TestListFileInfoSortsByName(t *testing.T) {
	files := listFileInfo{
		fakeInfo{name: "zeta"}, fakeInfo{name: "Alpha"}, fakeInfo{name: "beta"},
	}
	sort.Sort(files)
	got := []string{files[0].Name(), files[1].Name(), files[2].Name()}
	want := []string{"Alpha", "beta", "zeta"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}
}

// TestSetFileFiltersAppends keeps the documented contract: filters accumulate rather than
// replace, so a caller can add them in stages.
func TestSetFileFiltersAppends(t *testing.T) {
	fs := &FileSelect{}
	fs.SetFileFilters("*.go")
	fs.SetFileFilters("*.png", "*.jpg")
	if len(fs.fileFilters) != 3 {
		t.Fatalf("filters = %v, want 3", fs.fileFilters)
	}
}
