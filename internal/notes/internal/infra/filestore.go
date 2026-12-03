package infra

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/McReaper/rumblestrip-sandbox/internal/notes/internal/domain"
)

const ext = ".json"

type record struct {
	ID      string    `json:"id"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
	Tags    []string  `json:"tags,omitempty"`
	Created time.Time `json:"created"`
	Pinned  bool      `json:"pinned,omitempty"`
}

type FileStore struct {
	root *os.Root
}

func OpenFileStore(dir string) (*FileStore, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create the notes directory: %w", err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the notes directory: %w", err)
	}
	return &FileStore{root: root}, nil
}

func (s *FileStore) Close() error {
	return s.root.Close()
}

func (s *FileStore) Save(_ context.Context, n domain.Note) error {
	r := record{ID: string(n.ID), Title: string(n.Title), Body: n.Body, Created: n.Created, Pinned: n.Pinned}
	for _, t := range n.Tags {
		r.Tags = append(r.Tags, string(t))
	}
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("encode note %s: %w", n.ID, err)
	}
	f, err := s.root.OpenFile(string(n.ID)+ext, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("note %s already exists", n.ID)
	}
	if err != nil {
		return fmt.Errorf("create note %s: %w", n.ID, err)
	}
	_, werr := f.Write(data)
	cerr := f.Close()
	if err := errors.Join(werr, cerr); err != nil {
		return fmt.Errorf("write note %s: %w", n.ID, err)
	}
	return nil
}

func (s *FileStore) Newest(_ context.Context, limit int, tagged *domain.Tag) ([]domain.Note, error) {
	names, err := fs.Glob(s.root.FS(), "*"+ext)
	if err != nil {
		return nil, fmt.Errorf("list the notes: %w", err)
	}
	notes := make([]domain.Note, 0, len(names))
	for _, name := range names {
		n, err := s.read(name)
		if err != nil {
			return nil, err
		}
		if tagged == nil || n.HasTag(*tagged) {
			notes = append(notes, n)
		}
	}
	slices.SortFunc(notes, func(a, b domain.Note) int {
		return cmp.Or(domain.ListOrder(a, b), strings.Compare(string(a.ID), string(b.ID)))
	})
	return notes[:min(limit, len(notes))], nil
}

// WHY: the note is written to a file of its own, then renamed over the old
// one: a crash halfway leaves the note as it was, never half written.
func (s *FileStore) SetPinned(_ context.Context, id domain.NoteID, pinned bool) error {
	name := string(id) + ext
	r, err := s.readRecord(name)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("note %s: %w", id, domain.ErrNoNote)
	}
	if err != nil {
		return err
	}
	r.Pinned = pinned
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("encode note %s: %w", id, err)
	}
	if err := s.root.WriteFile(name+".tmp", data, 0o600); err != nil {
		return fmt.Errorf("write note %s: %w", id, err)
	}
	if err := s.root.Rename(name+".tmp", name); err != nil {
		return fmt.Errorf("write note %s: %w", id, err)
	}
	return nil
}

func (s *FileStore) readRecord(name string) (record, error) {
	data, err := s.root.ReadFile(name)
	if err != nil {
		return record{}, fmt.Errorf("read %s: %w", name, err)
	}
	var r record
	if err := json.Unmarshal(data, &r); err != nil {
		return record{}, fmt.Errorf("decode %s: %w", name, err)
	}
	return r, nil
}

func (s *FileStore) read(name string) (domain.Note, error) {
	r, err := s.readRecord(name)
	if err != nil {
		return domain.Note{}, err
	}
	id, err := domain.ParseNoteID(r.ID)
	if err != nil {
		return domain.Note{}, fmt.Errorf("decode %s: %w", name, err)
	}
	title, err := domain.ParseTitle(r.Title)
	if err != nil {
		return domain.Note{}, fmt.Errorf("decode %s: %w", name, err)
	}
	tags, err := domain.ParseTags(r.Tags)
	if err != nil {
		return domain.Note{}, fmt.Errorf("decode %s: %w", name, err)
	}
	return domain.Note{ID: id, Title: title, Body: r.Body, Tags: tags, Created: r.Created, Pinned: r.Pinned}, nil
}
