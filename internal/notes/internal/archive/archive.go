package archive

import (
	"context"
	"fmt"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/platform/op"
)

type Args struct {
	ID string `json:"id" jsonschema:"the id of the note to archive, as add_note returns it and list_notes shows it"`
}

type Out struct {
	ID string `json:"id"`
}

type Archiver interface {
	Archive(ctx context.Context, id domain.NoteID) error
}

type Archive struct {
	store Archiver
}

func New(store Archiver) *Archive {
	return &Archive{store: store}
}

func (a *Archive) Op() op.Op[Args, Out] {
	return op.Op[Args, Out]{
		Name:        "archive_note",
		Description: "Archives a note by its id: it is kept, but list_notes no longer shows it. Archiving an archived note leaves it archived. Refuses an id no note has, and a malformed id.",
		Effect:      op.Destructive,
		Example:     &Args{ID: "groceries-20261030t220509"},
		Run:         a.Run,
	}
}

func (a *Archive) Run(ctx context.Context, args Args) (Out, error) {
	id, err := domain.ParseNoteID(args.ID)
	if err != nil {
		return Out{}, fmt.Errorf("archive a note: %w", err)
	}
	if err := a.store.Archive(ctx, id); err != nil {
		return Out{}, fmt.Errorf("archive a note: %w", err)
	}
	return Out{ID: string(id)}, nil
}
