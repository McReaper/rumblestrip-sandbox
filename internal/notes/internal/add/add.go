package add

import (
	"context"
	"fmt"
	"time"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/platform/op"
)

type Args struct {
	Title string   `json:"title" jsonschema:"the note's title, at most 80 characters"`
	Body  string   `json:"body,omitempty" jsonschema:"the note's text"`
	Tags  []string `json:"tags,omitempty" jsonschema:"the note's tags, at most 10, each at most 30 characters; tags that differ only by case are one tag, kept in lowercase"`
}

type Out struct {
	ID string `json:"id"`
}

type Saver interface {
	Save(ctx context.Context, n domain.Note) error
}

type Add struct {
	store Saver
	now   func() time.Time
}

// WHY: the clock comes from the caller, so a test fixes the time a note gets.
func New(store Saver, now func() time.Time) *Add {
	return &Add{store: store, now: now}
}

func (a *Add) Op() op.Op[Args, Out] {
	return op.Op[Args, Out]{
		Name:        "add_note",
		Description: "Adds a note, with its tags if given, and returns its id. Never overwrites: a second note with the same title in the same second is refused. Refuses a blank tag, a tag over 30 characters and more than 10 tags.",
		Effect:      op.Additive,
		Example:     &Args{Title: "Groceries", Body: "eggs, milk, bread", Tags: []string{"food", "home"}},
		Run:         a.Run,
	}
}

func (a *Add) Run(ctx context.Context, args Args) (Out, error) {
	title, err := domain.ParseTitle(args.Title)
	if err != nil {
		return Out{}, fmt.Errorf("add a note: %w", err)
	}
	body, err := domain.ParseText(args.Body)
	if err != nil {
		return Out{}, fmt.Errorf("add a note: %w", err)
	}
	tags, err := domain.ParseTags(args.Tags)
	if err != nil {
		return Out{}, fmt.Errorf("add a note: %w", err)
	}
	n := domain.New(title, body, a.now())
	n.Tags = tags
	if err := a.store.Save(ctx, n); err != nil {
		return Out{}, fmt.Errorf("add a note: %w", err)
	}
	return Out{ID: string(n.ID)}, nil
}
