package domain_test

import (
	"slices"
	"testing"
	"time"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/google/go-cmp/cmp"
)

func pinned(n domain.Note) domain.Note {
	n.Pinned = true
	return n
}

func titles(notes []domain.Note) []string {
	var out []string
	for _, n := range notes {
		out = append(out, string(n.Title))
	}
	return out
}

// WHY: ListOrder answers like cmp.Compare, -1, 0 or +1, whichever rule
// decides, the pin or the date.
func TestListOrderAnswersLikeCompare(t *testing.T) {
	at := time.Date(2026, 10, 30, 22, 0, 0, 0, time.UTC)
	old, newest := domain.New("Old", "", at), domain.New("Newest", "", at.Add(time.Minute))
	cases := []struct {
		name string
		a, b domain.Note
		want int
	}{
		{"a pinned note before one that isn't", pinned(old), newest, -1},
		{"a note that isn't pinned after one that is", newest, pinned(old), 1},
		{"the same note", old, old, 0},
		{"a newer note before an older one", newest, old, -1},
		{"an older note after a newer one", old, newest, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := domain.ListOrder(c.a, c.b); got != c.want {
				t.Errorf("ListOrder = %d, want %d", got, c.want)
			}
		})
	}
}

func TestListOrder(t *testing.T) {
	at := time.Date(2026, 10, 30, 22, 0, 0, 0, time.UTC)
	old := domain.New("Old", "", at)
	middle := domain.New("Middle", "", at.Add(time.Minute))
	newest := domain.New("Newest", "", at.Add(2*time.Minute))
	cases := []struct {
		name  string
		notes []domain.Note
		want  []string
	}{
		{"newest first when none is pinned", []domain.Note{old, newest, middle}, []string{"Newest", "Middle", "Old"}},
		{"a pinned note before the newer ones", []domain.Note{newest, pinned(old), middle}, []string{"Old", "Newest", "Middle"}},
		{"the pinned notes newest first among themselves", []domain.Note{pinned(old), newest, pinned(middle)}, []string{"Middle", "Old", "Newest"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			notes := slices.Clone(c.notes)
			slices.SortFunc(notes, domain.ListOrder)
			if diff := cmp.Diff(c.want, titles(notes)); diff != "" {
				t.Errorf("sorted (-want +got):\n%s", diff)
			}
		})
	}
}
