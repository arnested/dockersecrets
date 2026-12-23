package dockersecrets_test

import (
	"errors"
	"fmt"
	"io/fs"
	"testing/fstest"

	"arnested.dk/go/dockersecrets"
)

// This example has no output comment, so "go test" compiles it but does not run
// it. If it ran, it would read a real secret from the computer.
//
//nolint:testableexamples // See above.
func ExampleRead() {
	password, err := dockersecrets.Read("db_password")
	if errors.Is(err, fs.ErrNotExist) {
		// Not in Docker, so use a fallback.
		password, err = dockersecrets.New("correcthorse"), nil
	}

	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(password) // [REDACTED]
}

func ExampleReadFS() {
	secrets := fstest.MapFS{"db_password": {Data: []byte("correcthorse\n")}}

	password, err := dockersecrets.ReadFS(secrets, "db_password")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("%v %q\n", password, password.Reveal())
	// Output: [REDACTED] "correcthorse"
}
