package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/McReaper/rumblestrip-sandbox/pkg/slug"
)

const MaxTitleRunes = 80

const MaxTextRunes = 1000

const MaxTagRunes = 30

const MaxTags = 10

var (
	ErrEmptyTitle    = errors.New("the title is empty")
	ErrNoSlugInTitle = errors.New("the title has no letter or digit to name the note by")
	ErrBadID         = errors.New("a note id is lowercase letters and digits joined by single hyphens")
	ErrEmptyTag      = errors.New("the tag is empty")
)

var idShape = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

type NoteID string

func ParseNoteID(s string) (NoteID, error) {
	if !idShape.MatchString(s) {
		return "", fmt.Errorf("note id %q: %w", s, ErrBadID)
	}
	return NoteID(s), nil
}

type Title string

type Tag string

type Note struct {
	ID      NoteID
	Title   Title
	Body    string
	Tags    []Tag
	Created time.Time
}

func ParseTitle(s string) (Title, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return "", ErrEmptyTitle
	}
	if n := utf8.RuneCountInString(t); n > MaxTitleRunes {
		return "", fmt.Errorf("the title has %d characters, the limit is %d", n, MaxTitleRunes)
	}
	if slug.Make(t) == "" {
		return "", ErrNoSlugInTitle
	}
	return Title(t), nil
}

func ParseText(s string) (string, error) {
	if n := utf8.RuneCountInString(s); n > MaxTextRunes {
		return "", fmt.Errorf("the text has %d characters, the limit is %d", n, MaxTextRunes)
	}
	return s, nil
}

// WHY: a tag is found whatever case it was typed in, so it is kept in
// lowercase.
func ParseTag(s string) (Tag, error) {
	t := strings.ToLower(strings.TrimSpace(s))
	if t == "" {
		return "", ErrEmptyTag
	}
	if n := utf8.RuneCountInString(t); n > MaxTagRunes {
		return "", fmt.Errorf("the tag %q has %d characters, the limit is %d", t, n, MaxTagRunes)
	}
	return Tag(t), nil
}

// WHY: tags that differ only by case are one tag, so the limit counts each
// once.
func ParseTags(ss []string) ([]Tag, error) {
	var tags []Tag
	for _, s := range ss {
		t, err := ParseTag(s)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(tags, t) {
			tags = append(tags, t)
		}
	}
	if len(tags) > MaxTags {
		return nil, fmt.Errorf("a note has at most %d tags, this one has %d", MaxTags, len(tags))
	}
	return tags, nil
}

func New(title Title, body string, at time.Time) Note {
	at = at.UTC()
	id := NoteID(slug.Make(string(title)) + "-" + at.Format("20060102t150405"))
	return Note{ID: id, Title: title, Body: body, Created: at}
}

func (n Note) Has(t Tag) bool {
	return slices.Contains(n.Tags, t)
}
