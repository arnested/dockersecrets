package dockersecrets

import (
	"fmt"
	"io/fs"
)

// Source is the name of a Docker secret, for use as a source of a flag. It
// implements the ValueSource interface of github.com/urfave/cli/v3.
//
// If you can, call [Read] in the action of the command instead, because
// Source has these limits:
//
//   - The flag holds the secret as an ordinary string.
//   - A secret that is empty or not readable looks like a missing secret.
//   - A user can type the value on the command line, where other users of the
//     computer can see it.
//   - It is only for string flags. For other types, the CLI package shows the
//     value in the error if it cannot parse it.
type Source string

// Lookup reads the secret from the same place as [Read] and returns the
// revealed value. It returns false if it cannot read the secret or the secret
// is empty.
func (s Source) Lookup() (string, bool) {
	return s.lookup(secretsFS())
}

// String describes the source. It does not show the value.
func (s Source) String() string {
	return fmt.Sprintf("Docker secret %q", string(s))
}

// GoString returns the source as Go syntax. It does not show the value.
func (s Source) GoString() string {
	return fmt.Sprintf("dockersecrets.Source(%q)", string(s))
}

func (s Source) lookup(fsys fs.FS) (string, bool) {
	secret, err := ReadFS(fsys, string(s))
	if err != nil {
		return "", false
	}

	return secret.Reveal(), true
}
