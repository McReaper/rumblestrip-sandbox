package list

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
	Limit *op.Limit `json:"limit,omitempty" jsonschema:"how many notes to return, the pinned ones first, then newest first: 1 to 100, 20 if not given"`
	Tag   *string   `json:"tag,omitempty" jsonschema:"only the notes with this tag, whatever its case; every note if not given"`
}

type Item struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Tags   []string `json:"tags,omitempty"`
	Pinned bool     `json:"pinned,omitempty"`
}

type Out struct {
	Notes []Item `json:"notes"`
}

type Reader interface {
	Newest(ctx context.Context, limit int, tagged *domain.Tag) ([]domain.Note, error)
}

type List struct {
	store Reader
}

func New(store Reader) *List {
	return &List{store: store}
}

func (l *List) Op() op.Op[Args, Out] {
	return op.Op[Args, Out]{
		Name:        "list_notes",
		Description: "Lists the notes, the pinned ones first, then the newest: their ids, titles, tags and whether they are pinned; with a tag, only the notes that have it.",
		Effect:      op.ReadOnly,
		Example:     &Args{Limit: new(op.Limit(defaultLimit)), Tag: new("food")},
		Run:         l.Run,
	}
}

func (l *List) Run(ctx context.Context, args Args) (Out, error) {
	limit, err := args.Limit.Within(defaultLimit, maxLimit)
	if err != nil {
		return Out{}, err
	}
	var tagged *domain.Tag
	if args.Tag != nil {
		t, err := domain.ParseTag(*args.Tag)
		if err != nil {
			return Out{}, fmt.Errorf("list the notes: %w", err)
		}
		tagged = &t
	}
	notes, err := l.store.Newest(ctx, limit, tagged)
	if err != nil {
		return Out{}, fmt.Errorf("list the notes: %w", err)
	}
	out := Out{Notes: make([]Item, 0, len(notes))}
	for _, n := range notes {
		item := Item{ID: string(n.ID), Title: string(n.Title), Pinned: n.Pinned}
		for _, t := range n.Tags {
			item.Tags = append(item.Tags, string(t))
		}
		out.Notes = append(out.Notes, item)
	}
	return out, nil
}
