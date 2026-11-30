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

func note(title string, minute int) domain.Note {
	return domain.New(domain.Title(title), "body of "+title, time.Date(2026, 10, 30, 22, minute, 0, 0, time.UTC))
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

func tagged(n domain.Note, tags ...domain.Tag) domain.Note {
	n.Tags = tags
	return n
}

func TestFileStoreKeepsTheTagsAndReturnsOnlyTheNotesOfATag(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	at := time.Date(2026, 10, 30, 22, 0, 0, 0, time.UTC)
	groceries := tagged(domain.New("Groceries", "", at), "food", "home")
	taxes := tagged(domain.New("Taxes", "", at.Add(time.Minute)), "admin")
	plain := domain.New("Plain", "", at.Add(2*time.Minute))
	for _, n := range []domain.Note{groceries, taxes, plain} {
		if err := s.Save(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	home := domain.Tag("home")
	got, err := s.Newest(ctx, 10, &home)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]domain.Note{groceries}, got); diff != "" {
		t.Errorf("Newest tagged home (-want +got):\n%s", diff)
	}
	all, err := s.Newest(ctx, 10, nil)
	if err != nil || len(all) != 3 {
		t.Fatalf("Newest with no tag = %d notes, %v; want 3", len(all), err)
	}
}

// WHY: the limit counts the notes of the tag, not every note: filtering
// after it would hide the older notes of a tag behind newer untagged ones.
func TestFileStoreAppliesTheLimitToTheNotesOfTheTag(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	at := time.Date(2026, 10, 30, 22, 0, 0, 0, time.UTC)
	old := tagged(domain.New("Old", "", at), "food")
	if err := s.Save(ctx, old); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(ctx, domain.New("Newer", "", at.Add(time.Minute))); err != nil {
		t.Fatal(err)
	}
	food := domain.Tag("food")
	got, err := s.Newest(ctx, 1, &food)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]domain.Note{old}, got); diff != "" {
		t.Errorf("Newest(1) tagged food (-want +got):\n%s", diff)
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
	bad := `{"id":"fine-1","title":"Fine","body":"","tags":[" "],"created":"2026-10-30T22:00:00Z"}`
	if err := os.WriteFile(filepath.Join(dir, "fine-1.json"), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Newest(context.Background(), 10, nil); !errors.Is(err, domain.ErrEmptyTag) {
		t.Fatalf("Newest err = %v, want ErrEmptyTag", err)
	}
}

func TestFileStoreLeavesAnArchivedNoteOutOfTheNewest(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	groceries := tagged(note("groceries", 2), "food")
	recipes := tagged(note("recipes", 1), "food")
	for _, n := range []domain.Note{groceries, recipes} {
		if err := s.Save(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Archive(ctx, groceries.ID); err != nil {
		t.Fatal(err)
	}
	food := domain.Tag("food")
	for _, tag := range []*domain.Tag{nil, &food} {
		got, err := s.Newest(ctx, 1, tag)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff([]domain.Note{recipes}, got); diff != "" {
			t.Errorf("Newest(1, %v) (-want +got):\n%s", tag, diff)
		}
	}
}

func TestFileStoreKeepsAnArchivedNote(t *testing.T) {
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
	ctx := context.Background()
	n := tagged(note("groceries", 1), "food")
	if err := s.Save(ctx, n); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.Archive(ctx, n.ID); err != nil {
			t.Fatalf("archive %s: %v", n.ID, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(dir, string(n.ID)+".json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, kept := range []string{`"body":"body of groceries"`, `"tags":["food"]`, `"archived":true`} {
		if !strings.Contains(string(data), kept) {
			t.Errorf("the archived note's file %s lacks %s", data, kept)
		}
	}
	names, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil || len(names) != 1 {
		t.Errorf("the notes directory holds %q, %v; want the note's file alone", names, err)
	}
}

func TestFileStoreRefusesToArchiveANoteThatDoesntExist(t *testing.T) {
	err := open(t).Archive(context.Background(), "groceries-20261030t220509")
	if err == nil {
		t.Fatal("archived a note that doesn't exist")
	}
	if !errors.Is(err, domain.ErrNoNote) || !strings.Contains(err.Error(), "no note groceries-20261030t220509") {
		t.Fatalf("err = %v, want ErrNoNote naming the id", err)
	}
}
