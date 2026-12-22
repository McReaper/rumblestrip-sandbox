// Package files holds the file plumbing every module shares: a file written
// whole or not at all.
package files

import (
	"errors"
	"fmt"
	"os"
)

// WriteAtomic writes data to name in root through a temporary file it then
// renames, so a reader sees the old content or the new one, never half of
// it. On a failure the temporary file is removed and name keeps its content.
// The file is the user's alone (0o600), as every file the app writes.
func WriteAtomic(root *os.Root, name string, data []byte) error {
	tmp := name + ".tmp"
	err := root.WriteFile(tmp, data, 0o600)
	if err == nil {
		err = root.Rename(tmp, name)
	}
	if err != nil {
		return errors.Join(fmt.Errorf("write %s: %w", name, err), root.RemoveAll(tmp))
	}
	return nil
}
