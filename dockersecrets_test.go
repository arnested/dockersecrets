package dockersecrets_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"

	"arnested.dk/go/dockersecrets"
)

func TestReadFS(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		content string
		reveal  string
	}{
		"plain":             {"correcthorse", "correcthorse"},
		"newline":           {"correcthorse\n", "correcthorse"},
		"windows newline":   {"correcthorse\r\n", "correcthorse"},
		"several newlines":  {"correcthorse\n\n", "correcthorse"},
		"spaces":            {" correct horse \n", " correct horse "},
		"several lines":     {"correct\nhorse\n", "correct\nhorse"},
		"binary":            {"\x00\xff\x0a\x80\x0a", "\x00\xff\x0a\x80"},
		"starts with lines": {"\ncorrecthorse", "\ncorrecthorse"},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fsys := fstest.MapFS{"password": {Data: []byte(test.content)}}

			secret, err := dockersecrets.ReadFS(fsys, "password")
			if err != nil {
				t.Fatal(err)
			}

			if secret.Reveal() != test.reveal {
				t.Errorf("Reveal() = %q, want %q", secret.Reveal(), test.reveal)
			}

			if string(secret.RevealRaw()) != test.content {
				t.Errorf("RevealRaw() = %q, want %q", secret.RevealRaw(), test.content)
			}
		})
	}
}

func TestReadFSErrors(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	for name, content := range map[string]string{"empty": "", "newline": "\n", "windows": "\r\n"} {
		err := os.WriteFile(filepath.Join(directory, name), []byte(content), 0o600)
		if err != nil {
			t.Fatal(err)
		}
	}

	tests := map[string]error{
		"empty":       dockersecrets.ErrEmpty,
		"newline":     dockersecrets.ErrEmpty,
		"windows":     dockersecrets.ErrEmpty,
		"missing":     fs.ErrNotExist,
		"":            fs.ErrInvalid,
		"../password": fs.ErrInvalid,
		"/etc/passwd": fs.ErrInvalid,
		".":           nil, // The error of the operating system for a directory.
	}

	for name, want := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			secret, err := dockersecrets.ReadFS(os.DirFS(directory), name)
			if err == nil {
				t.Fatal("got no error")
			}

			if want != nil && !errors.Is(err, want) {
				t.Errorf("got the error %q, want %q", err, want)
			}

			if !strings.Contains(err.Error(), `"`+name+`"`) {
				t.Errorf("the error %q does not have the name %q", err, name)
			}

			if secret.Reveal() != "" {
				t.Error("got a value together with an error")
			}
		})
	}
}

// Docker can use symbolic links to files outside the directory, for example in
// Windows containers.
func TestReadFSSymlink(t *testing.T) {
	t.Parallel()

	target := filepath.Join(t.TempDir(), "target")

	err := os.WriteFile(target, []byte("correcthorse"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()

	err = os.Symlink(target, filepath.Join(directory, "password"))
	if err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("Windows does not let all users make symbolic links: %v", err)
		}

		t.Fatal(err)
	}

	secret, err := dockersecrets.ReadFS(os.DirFS(directory), "password")
	if err != nil {
		t.Fatal(err)
	}

	if secret.Reveal() != "correcthorse" {
		t.Errorf("Reveal() = %q", secret.Reveal())
	}
}

func TestReadFSPermission(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("Windows does not have Unix file modes")
	}

	if os.Getuid() == 0 {
		t.Skip("root can read all files")
	}

	directory := t.TempDir()

	err := os.WriteFile(filepath.Join(directory, "password"), []byte("correcthorse"), 0o000)
	if err != nil {
		t.Fatal(err)
	}

	_, err = dockersecrets.ReadFS(os.DirFS(directory), "password")
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("got the error %v, want %v", err, fs.ErrPermission)
	}
}

func TestReadMissing(t *testing.T) {
	t.Parallel()

	_, err := dockersecrets.Read("dockersecrets-test-missing")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("got the error %v, want %v", err, fs.ErrNotExist)
	}
}
