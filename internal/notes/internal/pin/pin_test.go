package pin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/pin"
	"github.com/google/go-cmp/cmp"
)

type memStore struct {
	pinned map[domain.NoteID]bool
	err    error
}

func (s *memStore) SetPinned(_ context.Context, id domain.NoteID, pinned bool) error {
	if s.err != nil {
		return s.err
	}
	s.pinned[id] = pinned
	return nil
}

func TestPinSetsTheNotePinnedOrNot(t *testing.T) {
	cases := []struct {
		name  string
		unpin bool
		want  bool
	}{
		{"pinned by default", false, true},
		{"unpinned when asked", true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := &memStore{pinned: map[domain.NoteID]bool{}}
			out, err := pin.New(store).Run(context.Background(), pin.Args{ID: "groceries-1", Unpin: c.unpin})
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(map[domain.NoteID]bool{"groceries-1": c.want}, store.pinned); diff != "" {
				t.Errorf("the store (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(pin.Out{ID: "groceries-1", Pinned: c.want}, out); diff != "" {
				t.Errorf("Run (-want +got):\n%s", diff)
			}
		})
	}
}

func TestPinRefusesABadIDWithoutTouchingTheStore(t *testing.T) {
	store := &memStore{pinned: map[domain.NoteID]bool{}}
	_, err := pin.New(store).Run(context.Background(), pin.Args{ID: "Not an id"})
	if !errors.Is(err, domain.ErrBadID) {
		t.Fatalf("err = %v, want ErrBadID", err)
	}
	if len(store.pinned) != 0 {
		t.Errorf("the store was asked to pin %v", store.pinned)
	}
}

func TestPinReportsTheStoreRefusal(t *testing.T) {
	_, err := pin.New(&memStore{err: domain.ErrNoNote}).Run(context.Background(), pin.Args{ID: "nothing-1"})
	if !errors.Is(err, domain.ErrNoNote) {
		t.Fatalf("err = %v, want it to wrap ErrNoNote", err)
	}
}
