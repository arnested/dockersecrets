package dockersecrets

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// deniedFS is a file system where the process cannot open the files.
type deniedFS struct{}

func (deniedFS) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
}

func TestFallbackFS(t *testing.T) {
	t.Parallel()

	first := fstest.MapFS{
		"both":  {Data: []byte("first")},
		"empty": {Data: []byte("\n")},
	}
	second := fstest.MapFS{
		"both":   {Data: []byte("second")},
		"empty":  {Data: []byte("second")},
		"second": {Data: []byte("second")},
	}

	directory := os.DirFS(t.TempDir())
	noDirectory := os.DirFS(filepath.Join(t.TempDir(), "missing"))

	tests := map[string]struct {
		fsys  fallbackFS
		name  string
		value string
		err   error
	}{
		"in both":        {fallbackFS{first, second}, "both", "first", nil},
		"only in second": {fallbackFS{first, second}, "second", "second", nil},
		"empty in first": {fallbackFS{first, second}, "empty", "", ErrEmpty},
		"missing":        {fallbackFS{first, second}, "missing", "", fs.ErrNotExist},
		"no directory":   {fallbackFS{noDirectory, second}, "second", "second", nil},
		"invalid name":   {fallbackFS{directory, second}, "../both", "", fs.ErrInvalid},
		"not readable":   {fallbackFS{deniedFS{}, second}, "second", "", fs.ErrPermission},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			secret, err := ReadFS(test.fsys, test.name)
			if !errors.Is(err, test.err) {
				t.Errorf("got the error %v, want %v", err, test.err)
			}

			if secret.Reveal() != test.value {
				t.Errorf("Reveal() = %q, want %q", secret.Reveal(), test.value)
			}
		})
	}
}
