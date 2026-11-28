package domain_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"pgregory.net/rapid"
)

func TestParseTitle(t *testing.T) {
	t.Run("trims the spaces around it", func(t *testing.T) {
		got, err := domain.ParseTitle("  Groceries  ")
		if err != nil || got != "Groceries" {
			t.Fatalf("ParseTitle = %q, %v; want %q, nil", got, err, "Groceries")
		}
	})
	t.Run("refuses an empty title", func(t *testing.T) {
		if _, err := domain.ParseTitle("   "); !errors.Is(err, domain.ErrEmptyTitle) {
			t.Fatalf("err = %v, want ErrEmptyTitle", err)
		}
	})
	t.Run("refuses a title with nothing to name the note by", func(t *testing.T) {
		if _, err := domain.ParseTitle("?!"); !errors.Is(err, domain.ErrNoSlugInTitle) {
			t.Fatalf("err = %v, want ErrNoSlugInTitle", err)
		}
	})
	t.Run("accepts a title of exactly the limit", func(t *testing.T) {
		limit := strings.Repeat("é", domain.MaxTitleRunes)
		if got, err := domain.ParseTitle(limit); err != nil || string(got) != limit {
			t.Fatalf("ParseTitle = %q, %v; want the title, nil", got, err)
		}
	})
	t.Run("refuses a title over the limit, counted in characters", func(t *testing.T) {
		long := strings.Repeat("é", domain.MaxTitleRunes+1)
		_, err := domain.ParseTitle(long)
		if err == nil || !strings.Contains(err.Error(), "81 characters") {
			t.Fatalf("err = %v, want the count of characters", err)
		}
	})
}

func TestParseText(t *testing.T) {
	t.Run("accepts a text of exactly the limit", func(t *testing.T) {
		text := strings.Repeat("é", domain.MaxTextRunes)
		if got, err := domain.ParseText(text); err != nil || got != text {
			t.Fatalf("ParseText(%d characters) = %d characters, %v; want it back, nil", domain.MaxTextRunes, utf8.RuneCountInString(got), err)
		}
	})
	t.Run("refuses a text over the limit, counted in characters", func(t *testing.T) {
		_, err := domain.ParseText(strings.Repeat("é", domain.MaxTextRunes+1))
		if err == nil || !strings.Contains(err.Error(), "the text has 1001 characters, the limit is 1000") {
			t.Fatalf("err = %v, want the count and the limit", err)
		}
	})
}

func TestParseTitleAcceptsEveryTrimmedTitleWithinTheLimit(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := rapid.StringMatching(`[a-zA-Z0-9][a-zA-Z0-9 ]{0,78}[a-zA-Z0-9]`).Draw(t, "title")
		got, err := domain.ParseTitle(s)
		if err != nil || string(got) != s {
			t.Fatalf("ParseTitle(%q) = %q, %v", s, got, err)
		}
		if utf8.RuneCountInString(string(got)) > domain.MaxTitleRunes {
			t.Fatalf("accepted %d characters", utf8.RuneCountInString(string(got)))
		}
	})
}

func TestNewNamesTheNoteByItsTitleAndUTCTime(t *testing.T) {
	at := time.Date(2026, 10, 30, 23, 5, 9, 0, time.FixedZone("CET", 3600))
	n := domain.New("Buy milk", "two litres", at)
	if n.ID != "buy-milk-20261030t220509" {
		t.Errorf("ID = %q", n.ID)
	}
	if !n.Created.Equal(at) || n.Created.Location() != time.UTC {
		t.Errorf("Created = %v, want %v in UTC", n.Created, at)
	}
}

func TestParseNoteID(t *testing.T) {
	for _, ok := range []string{"buy-milk-20261030t220509", "a", "a1-b2"} {
		if got, err := domain.ParseNoteID(ok); err != nil || string(got) != ok {
			t.Errorf("ParseNoteID(%q) = %q, %v", ok, got, err)
		}
	}
	for _, bad := range []string{"", "-a", "a-", "a--b", "A", "../x", "a b", "a/b"} {
		if _, err := domain.ParseNoteID(bad); !errors.Is(err, domain.ErrBadID) {
			t.Errorf("ParseNoteID(%q) err = %v, want ErrBadID", bad, err)
		}
	}
}

func TestEveryNewNoteHasAnIDThatParses(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		title := rapid.StringMatching(`[a-zA-Z0-9][a-zA-Z0-9 ]{0,40}`).Draw(t, "title")
		n := domain.New(domain.Title(title), "", time.Unix(rapid.Int64Range(0, 4e9).Draw(t, "at"), 0))
		if _, err := domain.ParseNoteID(string(n.ID)); err != nil {
			t.Fatalf("New(%q) made id %q: %v", title, n.ID, err)
		}
	})
}

func TestParseTag(t *testing.T) {
	t.Run("trims the spaces around it and keeps it in lowercase", func(t *testing.T) {
		if got, err := domain.ParseTag("  Home Office "); err != nil || got != "home office" {
			t.Fatalf("ParseTag = %q, %v; want %q, nil", got, err, "home office")
		}
	})
	t.Run("refuses a blank tag", func(t *testing.T) {
		if _, err := domain.ParseTag(" \t "); !errors.Is(err, domain.ErrEmptyTag) {
			t.Fatalf("err = %v, want ErrEmptyTag", err)
		}
	})
	t.Run("accepts a tag of exactly the limit", func(t *testing.T) {
		limit := strings.Repeat("é", domain.MaxTagRunes)
		if got, err := domain.ParseTag(limit); err != nil || string(got) != limit {
			t.Fatalf("ParseTag = %q, %v; want the tag, nil", got, err)
		}
	})
	t.Run("refuses a tag over the limit, counted in characters", func(t *testing.T) {
		_, err := domain.ParseTag(strings.Repeat("é", domain.MaxTagRunes+1))
		if err == nil || !strings.Contains(err.Error(), "has 31 characters, the limit is 30") {
			t.Fatalf("err = %v, want the count and the limit", err)
		}
	})
}

func TestParseTags(t *testing.T) {
	t.Run("keeps each tag once, in the order first given", func(t *testing.T) {
		got, err := domain.ParseTags([]string{"Food", "home", "food", "HOME"})
		if err != nil || !slices.Equal(got, []domain.Tag{"food", "home"}) {
			t.Fatalf("ParseTags = %q, %v; want [food home], nil", got, err)
		}
	})
	t.Run("gives nil for no tags", func(t *testing.T) {
		if got, err := domain.ParseTags([]string{}); err != nil || got != nil {
			t.Fatalf("ParseTags([]) = %#v, %v; want nil, nil", got, err)
		}
	})
	t.Run("refuses a tag that doesn't parse", func(t *testing.T) {
		if _, err := domain.ParseTags([]string{"food", " "}); !errors.Is(err, domain.ErrEmptyTag) {
			t.Fatalf("err = %v, want ErrEmptyTag", err)
		}
	})
	t.Run("accepts exactly the limit of tags", func(t *testing.T) {
		if got, err := domain.ParseTags(distinct(domain.MaxTags)); err != nil || len(got) != domain.MaxTags {
			t.Fatalf("ParseTags = %d tags, %v; want %d, nil", len(got), err, domain.MaxTags)
		}
	})
	t.Run("refuses more tags than the limit", func(t *testing.T) {
		_, err := domain.ParseTags(distinct(domain.MaxTags + 1))
		if err == nil || !strings.Contains(err.Error(), "a note has at most 10 tags, this one has 11") {
			t.Fatalf("err = %v, want the limit and the count", err)
		}
	})
	t.Run("counts a tag given twice once", func(t *testing.T) {
		if _, err := domain.ParseTags(append(distinct(domain.MaxTags), "TAG-1")); err != nil {
			t.Fatalf("err = %v, want the repeated tag counted once", err)
		}
	})
}

func distinct(n int) []string {
	tags := make([]string, n)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag-%d", i+1)
	}
	return tags
}

func TestEveryParsedTagParsesBackToItself(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := rapid.String().Draw(t, "tag")
		tag, err := domain.ParseTag(s)
		if err != nil {
			return
		}
		again, err := domain.ParseTag(string(tag))
		if err != nil || again != tag {
			t.Fatalf("ParseTag(%q) = %q, which parses back to %q, %v", s, tag, again, err)
		}
	})
}

func TestANoteHasOnlyItsTags(t *testing.T) {
	n := domain.Note{Tags: []domain.Tag{"food", "home"}}
	if !n.Has("home") || n.Has("admin") {
		t.Errorf("Has(home) = %v, Has(admin) = %v; want true, false", n.Has("home"), n.Has("admin"))
	}
}

func FuzzParseTitle(f *testing.F) {
	for _, seed := range []string{"Groceries", "", "  x  ", "?!", strings.Repeat("a", 81)} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got, err := domain.ParseTitle(s)
		if err != nil {
			return
		}
		if string(got) != strings.TrimSpace(string(got)) || utf8.RuneCountInString(string(got)) > domain.MaxTitleRunes {
			t.Fatalf("ParseTitle(%q) accepted %q", s, got)
		}
	})
}
