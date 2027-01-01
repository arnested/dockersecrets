// Package dockersecrets reads Docker secrets into a type that does not show
// the value when you print, log or encode it.
//
// Docker shows each secret to a container as a file in [Dir]. [Read] reads
// the file with the name of the secret and returns a [Secret]. You get the
// value with [Secret.Reveal].
//
// The package has these limits:
//
//   - A [Secret] prevents accidental printing and logging. It does not
//     prevent deliberate access.
//   - The value is in normal Go memory. The package does not lock or erase
//     it, so a core dump can contain it.
//   - A revealed value is an ordinary string. The package cannot protect
//     copies of it.
//   - The process can still read the file of the secret.
//   - In a Windows container, Docker writes the secrets in clear text to the
//     disk of the container. It removes them when the container stops.
package dockersecrets

import (
	"errors"
	"fmt"
	"io/fs"
)

// ErrEmpty is returned when a secret has no content except line endings.
var ErrEmpty = errors.New("the secret is empty")

// Read reads the secret with the given name from [Dir].
//
// Docker Compose does not use [Dir] in Windows containers. If a secret is not
// in [Dir] on Windows, Read also looks in C:\run\secrets.
//
// The error matches [fs.ErrNotExist] if there is no such secret,
// [fs.ErrPermission] if the process cannot read it, [fs.ErrInvalid] if the
// name is not a valid path in the directory, and [ErrEmpty] if it is empty.
func Read(name string) (Secret, error) {
	return ReadFS(secretsFS(), name)
}

// ReadFS is like [Read], but it reads from fsys. Use it in tests, for example
// with [testing/fstest.MapFS].
func ReadFS(fsys fs.FS, name string) (Secret, error) {
	content, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Secret{}, fmt.Errorf("reading the Docker secret %q: %w", name, err)
	}

	secret := New(string(content))
	if secret.Reveal() == "" {
		return Secret{}, fmt.Errorf("reading the Docker secret %q: %w", name, ErrEmpty)
	}

	return secret, nil
}
