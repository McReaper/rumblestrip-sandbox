package archive_test

import (
	"context"
	"errors"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/archive"
	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
)

type memStore struct {
	archived []domain.NoteID
	err      error
}

func (s *memStore) Archive(_ context.Context, id domain.NoteID) error {
	s.archived = append(s.archived, id)
	return s.err
}

func TestArchiveArchivesTheNoteOfTheID(t *testing.T) {
	store := &memStore{}
	out, err := archive.New(store).Run(context.Background(), archive.Args{ID: "groceries-20261030t220509"})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.archived) != 1 || store.archived[0] != "groceries-20261030t220509" {
		t.Errorf("archived %q, want only groceries-20261030t220509", store.archived)
	}
	if out.ID != "groceries-20261030t220509" {
		t.Errorf("out.ID = %q, want groceries-20261030t220509", out.ID)
	}
}

func TestArchiveRefusesAMalformedIDWithoutTouchingTheStore(t *testing.T) {
	store := &memStore{}
	_, err := archive.New(store).Run(context.Background(), archive.Args{ID: "Groceries!"})
	if !errors.Is(err, domain.ErrBadID) {
		t.Fatalf("err = %v, want ErrBadID", err)
	}
	if len(store.archived) != 0 {
		t.Errorf("archived %q for a malformed id", store.archived)
	}
}

func TestArchiveReportsTheStoreFailure(t *testing.T) {
	_, err := archive.New(&memStore{err: domain.ErrNoNote}).Run(context.Background(), archive.Args{ID: "groceries-20261030t220509"})
	if !errors.Is(err, domain.ErrNoNote) {
		t.Fatalf("err = %v, want it to wrap ErrNoNote", err)
	}
}
