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
	Limit *int    `json:"limit,omitempty" jsonschema:"how many notes to return, newest first: 1 to 100, 20 if not given"`
	Tag   *string `json:"tag,omitempty" jsonschema:"only the notes with this tag, case ignored; all the notes if not given"`
}

type Item struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

type Out struct {
	Notes []Item `json:"notes"`
}

type Reader interface {
	Newest(ctx context.Context, limit int, tag *domain.Tag) ([]domain.Note, error)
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
		Description: "Lists the newest notes, their ids, titles and tags. Given a tag, lists only the notes that have it, case ignored; a blank tag is refused.",
		Effect:      op.ReadOnly,
		Example:     &Args{Limit: new(5), Tag: new("food")},
		Run:         l.Run,
	}
}

func (l *List) Run(ctx context.Context, args Args) (Out, error) {
	limit, err := op.Limit(args.Limit, defaultLimit, maxLimit)
	if err != nil {
		return Out{}, err
	}
	var tag *domain.Tag
	if args.Tag != nil {
		t, err := domain.ParseTag(*args.Tag)
		if err != nil {
			return Out{}, fmt.Errorf("list the notes: %w", err)
		}
		tag = &t
	}
	notes, err := l.store.Newest(ctx, limit, tag)
	if err != nil {
		return Out{}, fmt.Errorf("list the notes: %w", err)
	}
	out := Out{Notes: make([]Item, 0, len(notes))}
	for _, n := range notes {
		tags := make([]string, 0, len(n.Tags))
		for _, t := range n.Tags {
			tags = append(tags, string(t))
		}
		out.Notes = append(out.Notes, Item{ID: string(n.ID), Title: string(n.Title), Tags: tags})
	}
	return out, nil
}
