package dockersecrets

import (
	"fmt"
	"testing"
	"testing/fstest"
)

// valueSource is a copy of the ValueSource interface of
// github.com/urfave/cli/v3.
type valueSource interface {
	fmt.Stringer
	fmt.GoStringer

	Lookup() (string, bool)
}

var _ valueSource = Source("")

func TestSourceLookup(t *testing.T) {
	t.Parallel()

	fsys := fstest.MapFS{
		"password": {Data: []byte("correcthorse\n")},
		"empty":    {Data: []byte("\n")},
	}

	tests := map[Source]struct {
		value string
		found bool
	}{
		"password": {"correcthorse", true},
		"empty":    {"", false},
		"missing":  {"", false},
		"../bad":   {"", false},
	}

	for source, want := range tests {
		value, found := source.lookup(fsys)
		if value != want.value || found != want.found {
			t.Errorf("%s: got %q, %t, want %q, %t", source, value, found, want.value, want.found)
		}
	}

	_, found := Source("dockersecrets-test-missing").Lookup()
	if found {
		t.Error("found a secret that does not exist")
	}
}

func TestSourceString(t *testing.T) {
	t.Parallel()

	source := Source("password")

	if got := source.String(); got != `Docker secret "password"` {
		t.Errorf("String() = %s", got)
	}

	if got := fmt.Sprintf("%#v", source); got != `dockersecrets.Source("password")` {
		t.Errorf("GoString() = %s", got)
	}
}
