package files_test

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/platform/files"
)

func openRoot(t *testing.T) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	return root
}

func names(t *testing.T, root *os.Root) []string {
	t.Helper()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestWriteAtomicReplacesTheContentWholeForTheUserAlone(t *testing.T) {
	root := openRoot(t)
	if err := root.WriteFile("note.json", []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := files.WriteAtomic(root, "note.json", []byte("new")); err != nil {
		t.Fatal(err)
	}
	got, err := root.ReadFile("note.json")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new" {
		t.Errorf("note.json = %q, want %q", got, "new")
	}
	if got := names(t, root); !slices.Equal(got, []string{"note.json"}) {
		t.Errorf("the directory holds %v, want note.json alone", got)
	}
	info, err := root.Stat("note.json")
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("note.json's mode is %v, want 0600", info.Mode().Perm())
	}
}

func TestWriteAtomicKeepsTheContentAndLeavesNoTemporaryFileWhenTheRenameFails(t *testing.T) {
	root := openRoot(t)
	if err := root.Mkdir("note.json", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("note.json/inside", []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := files.WriteAtomic(root, "note.json", []byte("new"))
	if err == nil || strings.Contains(err.Error(), "remove") {
		t.Fatalf("WriteAtomic over a directory that isn't empty = %v, want the rename's error alone", err)
	}
	if got := names(t, root); !slices.Equal(got, []string{"note.json"}) {
		t.Errorf("the directory holds %v after the failure, want note.json alone", got)
	}
	kept, err := root.ReadFile("note.json/inside")
	if err != nil || string(kept) != "kept" {
		t.Errorf("note.json/inside = %q, %v; want it untouched", kept, err)
	}
}

func TestWriteAtomicFailsWhenItCannotCreateTheFile(t *testing.T) {
	root := openRoot(t)
	err := files.WriteAtomic(root, "missing/note.json", []byte("new"))
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("WriteAtomic into a missing directory = %v, want a not-exist error", err)
	}
}

// WHY: atomic means a reader never sees half a note, even while other
// writers write it; a plain write truncates the file first, so a reader
// catches it empty or cut.
func TestWriteAtomicNeverShowsAReaderHalfANote(t *testing.T) {
	root := openRoot(t)
	contents := []string{strings.Repeat("a", 64<<10), strings.Repeat("b", 64<<10)}
	if err := files.WriteAtomic(root, "note.json", []byte(contents[0])); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, c := range contents {
		wg.Go(func() {
			for range 200 {
				if err := files.WriteAtomic(root, "note.json", []byte(c)); err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	wg.Go(func() {
		for range 400 {
			got, err := root.ReadFile("note.json")
			if err != nil {
				t.Error(err)
				return
			}
			if !slices.Contains(contents, string(got)) {
				t.Errorf("a reader saw %d bytes, not a whole note", len(got))
				return
			}
		}
	})
	wg.Wait()
}
