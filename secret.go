package dockersecrets

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

const redacted = "[REDACTED]"

// Secret holds a secret value. It shows "[REDACTED]" when you print, log or
// encode it. Use [Secret.Reveal] to get the value.
//
// The zero value is an empty secret. You cannot compare secrets with ==.
type Secret struct {
	// The value is in a closure and not in a field. The fmt package does not
	// call the methods of a Secret in an unexported field of another struct.
	// It prints the fields instead, and for a function that is an address.
	reveal func() string
}

// New returns a [Secret] with a value that does not come from Docker, for
// example a fallback value.
func New(value string) Secret {
	return Secret{reveal: func() string { return value }}
}

// Reveal returns the value without the line endings at the end. Most text
// files end with a line ending that is not part of the secret.
func (s Secret) Reveal() string {
	return strings.TrimRight(s.raw(), "\r\n")
}

// RevealRaw returns a copy of the exact value, with all line endings. Use it
// for binary secrets.
func (s Secret) RevealRaw() []byte {
	return []byte(s.raw())
}

// String returns "[REDACTED]".
func (s Secret) String() string {
	return redacted
}

// Format writes "[REDACTED]" for all verbs.
func (s Secret) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, redacted)
}

// LogValue returns "[REDACTED]" as the value for [log/slog].
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// MarshalText returns "[REDACTED]". Encoders such as [encoding/json] use it.
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(redacted), nil
}

func (s Secret) raw() string {
	if s.reveal == nil {
		return ""
	}

	return s.reveal()
}
