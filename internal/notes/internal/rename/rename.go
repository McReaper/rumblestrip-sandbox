package rename

import (
	"context"
	"fmt"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/platform/op"
)

type Args struct {
	ID    string `json:"id" jsonschema:"the id of the note to rename, as add_note and list_notes return it"`
	Title string `json:"title" jsonschema:"the note's new title, at most 80 characters"`
}

type Out struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Renamer interface {
	Rename(ctx context.Context, id domain.NoteID, title domain.Title) error
}

type Rename struct {
	store Renamer
}

func New(store Renamer) *Rename {
	return &Rename{store: store}
}

func (r *Rename) Op() op.Op[Args, Out] {
	return op.Op[Args, Out]{
		Name:        "rename_note",
		Description: "Gives a note a new title. The note keeps its id, its text and its tags. Refuses an id no note has, and a title that is blank or over 80 characters.",
		Effect:      op.Destructive,
		Example:     &Args{ID: "groceries-20261030t220509", Title: "Shopping"},
		Run:         r.Run,
	}
}

func (r *Rename) Run(ctx context.Context, args Args) (Out, error) {
	id, err := domain.ParseNoteID(args.ID)
	if err != nil {
		return Out{}, fmt.Errorf("rename a note: %w", err)
	}
	title, err := domain.ParseTitle(args.Title)
	if err != nil {
		return Out{}, fmt.Errorf("rename a note: %w", err)
	}
	if err := r.store.Rename(ctx, id, title); err != nil {
		return Out{}, fmt.Errorf("rename a note: %w", err)
	}
	return Out{ID: string(id), Title: string(title)}, nil
}
