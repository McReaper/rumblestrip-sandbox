package search

import (
	"context"
	"fmt"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/platform/op"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type Args struct {
	Word  string `json:"word" jsonschema:"what the titles must hold, whatever its case, even inside a longer word; not blank"`
	Limit *int   `json:"limit,omitempty" jsonschema:"how many notes to return, newest first: 1 to 100, 20 if not given"`
}

type Item struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Tags  []string `json:"tags,omitempty"`
}

type Out struct {
	Notes []Item `json:"notes"`
}

type Reader interface {
	NewestTitled(ctx context.Context, limit int, w domain.Word) ([]domain.Note, error)
}

type Search struct {
	store Reader
}

func New(store Reader) *Search {
	return &Search{store: store}
}

func (s *Search) Op() op.Op[Args, Out] {
	return op.Op[Args, Out]{
		Name:        "search_notes",
		Description: "Finds the newest notes whose title holds a word, whatever its case, even inside a longer word, and returns their ids, titles and tags. Looks at the titles only, not the texts. Refuses a blank word.",
		Effect:      op.ReadOnly,
		Example:     &Args{Word: "milk", Limit: new(5)},
		Run:         s.Run,
	}
}

func (s *Search) Run(ctx context.Context, args Args) (Out, error) {
	limit, err := op.Limit(args.Limit, defaultLimit, maxLimit)
	if err != nil {
		return Out{}, err
	}
	word, err := domain.ParseWord(args.Word)
	if err != nil {
		return Out{}, fmt.Errorf("search the notes: %w", err)
	}
	notes, err := s.store.NewestTitled(ctx, limit, word)
	if err != nil {
		return Out{}, fmt.Errorf("search the notes: %w", err)
	}
	out := Out{Notes: make([]Item, 0, len(notes))}
	for _, n := range notes {
		item := Item{ID: string(n.ID), Title: string(n.Title)}
		for _, t := range n.Tags {
			item.Tags = append(item.Tags, string(t))
		}
		out.Notes = append(out.Notes, item)
	}
	return out, nil
}
