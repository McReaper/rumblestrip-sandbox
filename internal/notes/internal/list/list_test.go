package list_test

import (
	"context"
	"errors"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/list"
	"github.com/McReaper/rumblestrip-sandbox/internal/platform/op"
	"github.com/google/go-cmp/cmp"
)

type memStore struct {
	notes  []domain.Note
	asked  int
	tagged *domain.Tag
	err    error
}

func (s *memStore) Newest(_ context.Context, limit int, tagged *domain.Tag) ([]domain.Note, error) {
	s.asked = limit
	s.tagged = tagged
	return s.notes[:min(limit, len(s.notes))], s.err
}

func TestListAsksTheStoreForTheLimit(t *testing.T) {
	cases := []struct {
		name  string
		limit *op.Limit
		asked int
	}{
		{"20 when none is given", nil, 20},
		{"the one given", new(op.Limit(3)), 3},
		{"the smallest", new(op.Limit(1)), 1},
		{"100 at most", new(op.Limit(100)), 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := &memStore{}
			if _, err := list.New(store).Run(context.Background(), list.Args{Limit: c.limit}); err != nil {
				t.Fatal(err)
			}
			if store.asked != c.asked {
				t.Errorf("asked the store for %d, want %d", store.asked, c.asked)
			}
		})
	}
}

func TestListRefusesALimitOutOfRange(t *testing.T) {
	for _, n := range []op.Limit{0, -1, 101} {
		if _, err := list.New(&memStore{}).Run(context.Background(), list.Args{Limit: new(n)}); err == nil {
			t.Errorf("limit %d accepted", n)
		}
	}
}

func TestListReturnsIDsAndTitles(t *testing.T) {
	store := &memStore{notes: []domain.Note{{ID: "a-1", Title: "A", Body: "not listed"}, {ID: "b-2", Title: "B"}}}
	out, err := list.New(store).Run(context.Background(), list.Args{})
	if err != nil {
		t.Fatal(err)
	}
	want := list.Out{Notes: []list.Item{{ID: "a-1", Title: "A"}, {ID: "b-2", Title: "B"}}}
	if diff := cmp.Diff(want, out); diff != "" {
		t.Errorf("Run (-want +got):\n%s", diff)
	}
}

func TestListReportsTheStoreFailure(t *testing.T) {
	boom := errors.New("disk gone")
	_, err := list.New(&memStore{err: boom}).Run(context.Background(), list.Args{})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}

func TestListAsksTheStoreForTheTag(t *testing.T) {
	food := domain.Tag("food")
	cases := []struct {
		name   string
		tag    *string
		tagged *domain.Tag
	}{
		{"every note when none is given", nil, nil},
		{"the one given, trimmed and in lowercase", new(" Food "), &food},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := &memStore{}
			if _, err := list.New(store).Run(context.Background(), list.Args{Tag: c.tag}); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(c.tagged, store.tagged); diff != "" {
				t.Errorf("the tag asked of the store (-want +got):\n%s", diff)
			}
		})
	}
}

func TestListRefusesABlankTagWithoutReading(t *testing.T) {
	store := &memStore{asked: -1}
	_, err := list.New(store).Run(context.Background(), list.Args{Tag: new(" ")})
	if !errors.Is(err, domain.ErrEmptyTag) {
		t.Fatalf("err = %v, want ErrEmptyTag", err)
	}
	if store.asked != -1 {
		t.Errorf("read the store for a blank tag")
	}
}

func TestListSaysWhichNotesArePinned(t *testing.T) {
	store := &memStore{notes: []domain.Note{{ID: "a-1", Title: "A", Pinned: true}, {ID: "b-2", Title: "B"}}}
	out, err := list.New(store).Run(context.Background(), list.Args{})
	if err != nil {
		t.Fatal(err)
	}
	want := list.Out{Notes: []list.Item{{ID: "a-1", Title: "A", Pinned: true}, {ID: "b-2", Title: "B"}}}
	if diff := cmp.Diff(want, out); diff != "" {
		t.Errorf("Run (-want +got):\n%s", diff)
	}
}

func TestListReturnsEachNotesTags(t *testing.T) {
	store := &memStore{notes: []domain.Note{{ID: "a-1", Title: "A", Tags: []domain.Tag{"food", "home"}}}}
	out, err := list.New(store).Run(context.Background(), list.Args{})
	if err != nil {
		t.Fatal(err)
	}
	want := list.Out{Notes: []list.Item{{ID: "a-1", Title: "A", Tags: []string{"food", "home"}}}}
	if diff := cmp.Diff(want, out); diff != "" {
		t.Errorf("Run (-want +got):\n%s", diff)
	}
}
