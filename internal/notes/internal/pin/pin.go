package pin

import (
	"context"
	"fmt"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/McReaper/rumblestrip-sandbox/internal/platform/op"
)

type Args struct {
	ID    string `json:"id" jsonschema:"the id of the note, as list_notes gives it"`
	Unpin bool   `json:"unpin,omitempty" jsonschema:"true to unpin the note instead, so it goes back to its place in the list"`
}

type Out struct {
	ID     string `json:"id"`
	Pinned bool   `json:"pinned"`
}

type Pinner interface {
	SetPinned(ctx context.Context, id domain.NoteID, pinned bool) error
}

type Pin struct {
	store Pinner
}

func New(store Pinner) *Pin {
	return &Pin{store: store}
}

func (p *Pin) Op() op.Op[Args, Out] {
	return op.Op[Args, Out]{
		Name:        "pin_note",
		Description: "Pins a note, so list_notes shows it at the head of the list, before the notes that aren't pinned; with unpin, puts it back in its place. Pinning a pinned note changes nothing. Refuses an id no note has.",
		Effect:      op.Destructive,
		Example:     &Args{ID: "groceries-20261030t220509"},
		Run:         p.Run,
	}
}

func (p *Pin) Run(ctx context.Context, args Args) (Out, error) {
	id, err := domain.ParseNoteID(args.ID)
	if err != nil {
		return Out{}, fmt.Errorf("pin a note: %w", err)
	}
	pinned := !args.Unpin
	if err := p.store.SetPinned(ctx, id, pinned); err != nil {
		return Out{}, fmt.Errorf("pin a note: %w", err)
	}
	return Out{ID: string(id), Pinned: pinned}, nil
}
