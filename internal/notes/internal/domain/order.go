package domain

import "cmp"

// WHY: the order is a rule of the app, not of the files: a pinned note
// stays at the head of the list whatever store reads it.
func ListOrder(a, b Note) int {
	return cmp.Or(cmp.Compare(a.pinRank(), b.pinRank()), b.Created.Compare(a.Created))
}

// WHY: a pinned note ranks before every note that isn't, whatever its date.
func (n Note) pinRank() int {
	if n.Pinned {
		return 0
	}
	return 1
}
