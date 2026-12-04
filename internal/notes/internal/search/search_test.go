package search_test

import (
	"context"
	"errors"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/search"
	"github.com/google/go-cmp/cmp"
)

type memStore struct {
	notes []domain.Note
	asked int
	word  domain.Word
	err   error
}

func (s *memStore) NewestTitled(_ context.Context, limit int, w domain.Word) ([]domain.Note, error) {
	s.asked = limit
	s.word = w
	return s.notes[:min(limit, len(s.notes))], s.err
}

func TestSearchAsksTheStoreForTheWordTrimmedAndInLowercase(t *testing.T) {
	store := &memStore{}
	if _, err := search.New(store).Run(context.Background(), search.Args{Word: " MILK "}); err != nil {
		t.Fatal(err)
	}
	if store.word != "milk" {
		t.Errorf("asked the store for %q, want %q", store.word, "milk")
	}
}

func TestSearchAsksTheStoreForTheLimit(t *testing.T) {
	cases := []struct {
		name  string
		limit *int
		asked int
	}{
		{"20 when none is given", nil, 20},
		{"the one given", new(3), 3},
		{"the smallest", new(1), 1},
		{"100 at most", new(100), 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store := &memStore{}
			if _, err := search.New(store).Run(context.Background(), search.Args{Word: "milk", Limit: c.limit}); err != nil {
				t.Fatal(err)
			}
			if store.asked != c.asked {
				t.Errorf("asked the store for %d, want %d", store.asked, c.asked)
			}
		})
	}
}

func TestSearchRefusesALimitOutOfRange(t *testing.T) {
	for _, n := range []int{0, -1, 101} {
		if _, err := search.New(&memStore{}).Run(context.Background(), search.Args{Word: "milk", Limit: new(n)}); err == nil {
			t.Errorf("limit %d accepted", n)
		}
	}
}

func TestSearchRefusesABlankWordWithoutReading(t *testing.T) {
	store := &memStore{asked: -1}
	_, err := search.New(store).Run(context.Background(), search.Args{Word: " "})
	if !errors.Is(err, domain.ErrEmptyWord) {
		t.Fatalf("err = %v, want ErrEmptyWord", err)
	}
	if store.asked != -1 {
		t.Errorf("read the store for a blank word")
	}
}

func TestSearchReturnsTheNotesIDsTitlesAndTags(t *testing.T) {
	store := &memStore{notes: []domain.Note{
		{ID: "buy-milk-1", Title: "Buy milk", Body: "not returned", Tags: []domain.Tag{"food", "home"}},
		{ID: "oat-milk-2", Title: "Oat milk"},
	}}
	out, err := search.New(store).Run(context.Background(), search.Args{Word: "milk"})
	if err != nil {
		t.Fatal(err)
	}
	want := search.Out{Notes: []search.Item{
		{ID: "buy-milk-1", Title: "Buy milk", Tags: []string{"food", "home"}},
		{ID: "oat-milk-2", Title: "Oat milk"},
	}}
	if diff := cmp.Diff(want, out); diff != "" {
		t.Errorf("Run (-want +got):\n%s", diff)
	}
}

func TestSearchReportsTheStoreFailure(t *testing.T) {
	boom := errors.New("disk gone")
	_, err := search.New(&memStore{err: boom}).Run(context.Background(), search.Args{Word: "milk"})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want it to wrap %v", err, boom)
	}
}
