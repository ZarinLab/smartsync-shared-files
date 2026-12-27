package filesystem

import (
	"context"
	"io/fs"
	"testing"
	"testing/fstest"
)

type observedFS struct {
	fs.FS
	reads []string
}

func (f *observedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	f.reads = append(f.reads, name)
	return fs.ReadDir(f.FS, name)
}

func TestRemotePrefixSkipsHistory(t *testing.T) {
	tree := fstest.MapFS{
		"asset/Confidence/2026/01/state":     {},
		"asset/Confidence/processed/state":   {},
		"asset/Confidence/remote/state":      {},
		"asset/Confidence/remote/other/keys": {},
		"asset/Confidence/remote-copy/state": {},
		"asset/Confidence/remote.data":       {},
	}
	for _, tt := range []struct {
		prefix string
		want   int
	}{
		{"asset/Confidence/remote", 4},
		{"asset/Confidence/rem", 4},
		{"asset/Confidence/remote/", 2},
		{"asset/Confidence/remote/st", 1},
		{"asset/Confidence/missing", 0},
		{"asset/Confidence/", 6},
		{"", 6},
	} {
		t.Run(tt.prefix, func(t *testing.T) {
			f := &observedFS{FS: tree}
			got, err := listFiles(context.Background(), f, tt.prefix)
			if err != nil || len(got) != tt.want {
				t.Fatalf("count %d, error %v", len(got), err)
			}
			if tt.want == 6 {
				return
			}
			for _, dir := range f.reads {
				if dir == "asset/Confidence/2026" || dir == "asset/Confidence/processed" {
					t.Errorf("unexpected directory read %q", dir)
				}
			}
		})
	}
}
