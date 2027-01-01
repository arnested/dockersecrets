package dockersecrets

import (
	"errors"
	"io/fs"
)

// fallbackFS opens a file from the first file system that has it. All other
// errors than [fs.ErrNotExist] stop the search, so that a secret that is not
// readable does not look like a missing secret.
type fallbackFS []fs.FS

func (f fallbackFS) Open(name string) (fs.File, error) {
	for _, fsys := range f {
		file, err := fsys.Open(name)
		if !errors.Is(err, fs.ErrNotExist) {
			return file, err //nolint:wrapcheck // ReadFS wraps the error.
		}
	}

	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}
