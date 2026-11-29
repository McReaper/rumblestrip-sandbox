package domain_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
	"github.com/google/go-cmp/cmp"
)

func TestParseTag(t *testing.T) {
	t.Run("trims it and keeps it in lowercase", func(t *testing.T) {
		if got, err := domain.ParseTag("  Food "); err != nil || got != "food" {
			t.Fatalf("ParseTag = %q, %v; want %q, nil", got, err, "food")
		}
	})
	t.Run("refuses a blank tag", func(t *testing.T) {
		if _, err := domain.ParseTag(" "); !errors.Is(err, domain.ErrEmptyTag) {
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

func tags(n int) []string {
	ss := make([]string, n)
	for i := range ss {
		ss[i] = fmt.Sprintf("t%d", i)
	}
	return ss
}

func TestParseTags(t *testing.T) {
	t.Run("keeps the order given, once each, ignoring case", func(t *testing.T) {
		got, err := domain.ParseTags([]string{"Home", "food", "home", "FOOD"})
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff([]domain.Tag{"home", "food"}, got); diff != "" {
			t.Errorf("ParseTags (-want +got):\n%s", diff)
		}
	})
	t.Run("accepts no tag", func(t *testing.T) {
		if got, err := domain.ParseTags(nil); err != nil || len(got) != 0 {
			t.Fatalf("ParseTags(nil) = %q, %v", got, err)
		}
	})
	t.Run("refuses a bad tag among them", func(t *testing.T) {
		if _, err := domain.ParseTags([]string{"food", " "}); !errors.Is(err, domain.ErrEmptyTag) {
			t.Fatalf("err = %v, want ErrEmptyTag", err)
		}
	})
	t.Run("accepts exactly the limit", func(t *testing.T) {
		if got, err := domain.ParseTags(tags(domain.MaxTags)); err != nil || len(got) != domain.MaxTags {
			t.Fatalf("ParseTags = %d tags, %v", len(got), err)
		}
	})
	t.Run("refuses more than the limit", func(t *testing.T) {
		_, err := domain.ParseTags(tags(domain.MaxTags + 1))
		if err == nil || !strings.Contains(err.Error(), "at most 10 tags, this one has 11") {
			t.Fatalf("err = %v, want the limit and the count", err)
		}
	})
	t.Run("counts tags that differ only by case once", func(t *testing.T) {
		ss := append(tags(domain.MaxTags), "T0")
		if got, err := domain.ParseTags(ss); err != nil || len(got) != domain.MaxTags {
			t.Fatalf("ParseTags = %d tags, %v", len(got), err)
		}
	})
}

func TestHasTag(t *testing.T) {
	n := domain.Note{Tags: []domain.Tag{"food", "home"}}
	if !n.HasTag("home") || n.HasTag("admin") {
		t.Errorf("HasTag of %q: home %v, admin %v", n.Tags, n.HasTag("home"), n.HasTag("admin"))
	}
}
