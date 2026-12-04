package domain

import (
	"errors"
	"strings"
)

var ErrEmptyWord = errors.New("the word is empty")

type Word string

func ParseWord(s string) (Word, error) {
	w := strings.ToLower(strings.TrimSpace(s))
	if w == "" {
		return "", ErrEmptyWord
	}
	return Word(w), nil
}

func (n Note) TitleHolds(w Word) bool {
	return strings.Contains(strings.ToLower(string(n.Title)), string(w))
}
