package rename_test

import (
	"context"
	"errors"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/rename"
)

type memStore struct {
	calls int
	id    domain.NoteID
	title domain.Title
	err   error
}

func (s *memStore) Rename(_ context.Context, id domain.NoteID, title domain.Title) error {
	s.calls++
	s.id, s.title = id, title
	return s.err
}

func TestRenameGivesTheStoreTheIDAndTheTrimmedTitle(t *testing.T) {
	store := &memStore{}
	out, err := rename.New(store).Run(context.Background(), rename.Args{ID: "groceries-20261030t220509", Title: " Shopping "})
	if err != nil {
		t.Fatal(err)
	}
	if store.calls != 1 || store.id != "groceries-20261030t220509" || store.title != "Shopping" {
		t.Errorf("the store was asked %d times to rename %q to %q", store.calls, store.id, store.title)
	}
	if out != (rename.Out{ID: "groceries-20261030t220509", Title: "Shopping"}) {
		t.Errorf("Out = %+v", out)
	}
}

func TestRenameRefusesABadIDWithoutAskingTheStore(t *testing.T) {
	store := &memStore{}
	_, err := rename.New(store).Run(context.Background(), rename.Args{ID: "Groceries!", Title: "Shopping"})
	if !errors.Is(err, domain.ErrBadID) {
		t.Fatalf("err = %v, want ErrBadID", err)
	}
	if store.calls != 0 {
		t.Errorf("the store was asked %d times", store.calls)
	}
}

func TestRenameRefusesABadTitleWithoutAskingTheStore(t *testing.T) {
	store := &memStore{}
	_, err := rename.New(store).Run(context.Background(), rename.Args{ID: "groceries-1", Title: "  "})
	if !errors.Is(err, domain.ErrEmptyTitle) {
		t.Fatalf("err = %v, want ErrEmptyTitle", err)
	}
	if store.calls != 0 {
		t.Errorf("the store was asked %d times", store.calls)
	}
}

func TestRenameReportsTheStoreFailure(t *testing.T) {
	boom := errors.New("there is no note groceries-1")
	_, err := rename.New(&memStore{err: boom}).Run(context.Background(), rename.Args{ID: "groceries-1", Title: "Shopping"})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}
