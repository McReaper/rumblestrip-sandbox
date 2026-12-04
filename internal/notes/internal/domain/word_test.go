package domain_test

import (
	"errors"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
)

func TestParseWord(t *testing.T) {
	t.Run("trims it and keeps it in lowercase", func(t *testing.T) {
		if got, err := domain.ParseWord("  Milk "); err != nil || got != "milk" {
			t.Fatalf("ParseWord = %q, %v; want %q, nil", got, err, "milk")
		}
	})
	t.Run("refuses a blank word", func(t *testing.T) {
		if _, err := domain.ParseWord(" "); !errors.Is(err, domain.ErrEmptyWord) {
			t.Fatalf("err = %v, want ErrEmptyWord", err)
		}
	})
}

func TestTitleHolds(t *testing.T) {
	n := domain.Note{Title: "Buy Milk"}
	cases := []struct {
		word domain.Word
		want bool
	}{
		{"milk", true},
		{"buy milk", true},
		{"mil", true},
		{"bread", false},
	}
	for _, c := range cases {
		if got := n.TitleHolds(c.word); got != c.want {
			t.Errorf("TitleHolds(%q) of %q = %v, want %v", c.word, n.Title, got, c.want)
		}
	}
}
