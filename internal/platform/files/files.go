// Package files holds the file plumbing every module shares: a file written
// whole or not at all.
package files

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
)

// WriteAtomic writes data to name in root through a temporary file of its
// own, synced, then renamed over name: a reader sees the old content or the
// new one, never half of it, even with writers at once or after a crash. On
// a failure the temporary file is removed and name keeps its content. The
// file is the user's alone (0o600), as every file the app writes.
//
// WHY: each write gets a temporary name no other writer has, created only
// if it doesn't exist, so two writers never share one, and a file left over
// can't lend it its mode.
func WriteAtomic(root *os.Root, name string, data []byte) error {
	tmp := name + "." + rand.Text() + ".tmp"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	_, err = f.Write(data)
	err = errors.Join(err, f.Sync(), f.Close())
	if err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", name, err), root.Remove(tmp))
	}
	return nil
}
