package dockersecrets_test

import (
	"errors"
	"fmt"
	"io/fs"
	"testing/fstest"

	"arnested.dk/go/dockersecrets"
)

func ExampleRead() {
	password, err := dockersecrets.Read("example_password")
	if errors.Is(err, fs.ErrNotExist) {
		// Not in Docker, so use a fallback.
		password, err = dockersecrets.New("correcthorse"), nil
	}

	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(password)
	fmt.Println(password.Reveal())
	// Output:
	// [REDACTED]
	// correcthorse
}

func ExampleReadFS() {
	secrets := fstest.MapFS{"ms_password": {Data: []byte("correcthorse\n")}}

	password, err := dockersecrets.ReadFS(secrets, "ms_password")
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Printf("%v %q\n", password, password.Reveal())
	// Output: [REDACTED] "correcthorse"
}
