package infra_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/infra"
	"github.com/google/go-cmp/cmp"
)

func open(t *testing.T) *infra.FileStore {
	t.Helper()
	s, err := infra.OpenFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s
}

func note(title string, minute int, tags ...domain.Tag) domain.Note {
	n := domain.New(domain.Title(title), "body of "+title, time.Date(2026, 10, 30, 22, minute, 0, 0, time.UTC))
	n.Tags = append([]domain.Tag{}, tags...)
	return n
}

func save(t *testing.T, s *infra.FileStore, notes ...domain.Note) {
	t.Helper()
	for _, n := range notes {
		if err := s.Save(context.Background(), n); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFileStoreReturnsTheNewestFirstUpToTheLimit(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	for i, title := range []string{"old", "newest", "middle"} {
		if err := s.Save(ctx, note(title, []int{1, 3, 2}[i])); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Newest(ctx, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Note{note("newest", 3), note("middle", 2)}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Newest (-want +got):\n%s", diff)
	}
}

func TestFileStoreRefusesARecordWithABadID(t *testing.T) {
	dir := t.TempDir()
	s, err := infra.OpenFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	bad := `{"id":"../escape","title":"Fine","body":"","created":"2026-10-30T22:00:00Z"}`
	if err := os.WriteFile(filepath.Join(dir, "x.json"), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Newest(context.Background(), 10, nil); !errors.Is(err, domain.ErrBadID) {
		t.Fatalf("Newest err = %v, want ErrBadID", err)
	}
}

func TestFileStoreNeverOverwritesANote(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if err := s.Save(ctx, note("same", 1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(ctx, note("same", 1)); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("the second save of the same id: err = %v, want it to say the note already exists", err)
	}
	got, err := s.Newest(ctx, 10, nil)
	if err != nil || len(got) != 1 || got[0].Body != "body of same" {
		t.Fatalf("Newest = %+v, %v", got, err)
	}
}

func TestFileStoreKeepsANotesTags(t *testing.T) {
	s := open(t)
	save(t, s, note("tagged", 1, "food", "home"))
	got, err := s.Newest(context.Background(), 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]domain.Note{note("tagged", 1, "food", "home")}, got); diff != "" {
		t.Errorf("Newest (-want +got):\n%s", diff)
	}
}

func TestFileStoreReturnsOnlyTheNotesOfATagUpToTheLimit(t *testing.T) {
	s := open(t)
	save(t, s, note("old food", 1, "food"), note("admin", 2, "admin"), note("middle food", 3, "home", "food"), note("newest food", 4, "food"), note("untagged", 5))
	food := domain.Tag("food")
	got, err := s.Newest(context.Background(), 2, &food)
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Note{note("newest food", 4, "food"), note("middle food", 3, "home", "food")}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Newest (-want +got):\n%s", diff)
	}
}

func TestFileStoreReadsANoteSavedWithoutTags(t *testing.T) {
	dir := t.TempDir()
	s, err := infra.OpenFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	old := `{"id":"old-20261030t220000","title":"Old","body":"","created":"2026-10-30T22:00:00Z"}`
	if err := os.WriteFile(filepath.Join(dir, "old-20261030t220000.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := s.Newest(context.Background(), 10, nil)
	if err != nil || len(got) != 1 || len(got[0].Tags) != 0 {
		t.Fatalf("Newest = %+v, %v; want the old note, with no tags", got, err)
	}
}

func TestFileStoreRefusesARecordWithABadTag(t *testing.T) {
	dir := t.TempDir()
	s, err := infra.OpenFileStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	bad := `{"id":"x-20261030t220000","title":"Fine","body":"","tags":[" "],"created":"2026-10-30T22:00:00Z"}`
	if err := os.WriteFile(filepath.Join(dir, "x.json"), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Newest(context.Background(), 10, nil); !errors.Is(err, domain.ErrEmptyTag) {
		t.Fatalf("Newest err = %v, want ErrEmptyTag", err)
	}
}
