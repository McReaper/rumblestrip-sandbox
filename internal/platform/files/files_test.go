package files_test

import (
	"os"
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

func TestWriteAtomicReplacesTheContentWhole(t *testing.T) {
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
	if _, err := root.Stat("note.json.tmp"); !os.IsNotExist(err) {
		t.Errorf("the temporary file stays: %v", err)
	}
}

func TestWriteAtomicLeavesNoTemporaryFileWhenTheRenameFails(t *testing.T) {
	root := openRoot(t)
	if err := root.Mkdir("note.json", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("note.json/inside", []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := files.WriteAtomic(root, "note.json", []byte("new")); err == nil {
		t.Fatal("WriteAtomic over a directory that isn't empty succeeded")
	}
	if _, err := root.Stat("note.json.tmp"); !os.IsNotExist(err) {
		t.Errorf("the temporary file stays after the failure: %v", err)
	}
}
