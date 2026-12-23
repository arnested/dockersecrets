package dockersecrets_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"arnested.dk/go/dockersecrets"
)

const (
	value    = "correcthorse"
	redacted = "[REDACTED]"
)

type exported struct {
	Password dockersecrets.Secret `json:"password" xml:"password"`
}

type unexported struct {
	password dockersecrets.Secret
}

type nested struct {
	inner   *unexported
	secrets []dockersecrets.Secret
	byName  map[string]dockersecrets.Secret
}

// refuseValue fails the test if the output has the value in some form.
func refuseValue(t *testing.T, output string) {
	t.Helper()

	forms := []string{
		value,
		hex.EncodeToString([]byte(value)),
		fmt.Sprintf("% x", value),
		strings.Trim(fmt.Sprintf("%d", []byte(value)), "[]"),
	}

	for _, form := range forms {
		if strings.Contains(strings.ToLower(output), form) {
			t.Errorf("the output has the value as %q: %s", form, output)
		}
	}
}

func TestFormat(t *testing.T) {
	t.Parallel()

	secret := dockersecrets.New(value)
	values := map[string]any{
		"secret":     secret,
		"pointer":    &secret,
		"slice":      []dockersecrets.Secret{secret},
		"map":        map[string]dockersecrets.Secret{"password": secret},
		"exported":   exported{Password: secret},
		"unexported": unexported{password: secret},
		"nested": &nested{
			inner:   &unexported{password: secret},
			secrets: []dockersecrets.Secret{secret},
			byName:  map[string]dockersecrets.Secret{"password": secret},
		},
	}

	for name, value := range values {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%X", "% x", "%d", "%p", "%c", "%20v"} {
			output := fmt.Sprintf(verb, value)
			refuseValue(t, output)

			if verb != "%p" && (name == "secret" || name == "pointer" || name == "exported") &&
				!strings.Contains(output, redacted) {
				t.Errorf("%s with %s gives %q", name, verb, output)
			}
		}
	}

	if secret.String() != redacted {
		t.Errorf("String() = %q", secret.String())
	}
}

func TestSlog(t *testing.T) {
	t.Parallel()

	secret := dockersecrets.New(value)

	var output bytes.Buffer

	for _, handler := range []slog.Handler{slog.NewTextHandler(&output, nil), slog.NewJSONHandler(&output, nil)} {
		logger := slog.New(handler)

		output.Reset()
		logger.Info("test", "password", secret)
		refuseValue(t, output.String())

		if !strings.Contains(output.String(), redacted) {
			t.Errorf("unexpected log: %s", output.String())
		}

		logger.Info("test", "exported", exported{Password: secret}, "unexported", unexported{password: secret})
		refuseValue(t, output.String())
	}
}

func TestEncode(t *testing.T) {
	t.Parallel()

	secret := dockersecrets.New(value)

	output, err := json.Marshal(exported{Password: secret})
	if err != nil {
		t.Fatal(err)
	}

	if string(output) != `{"password":"[REDACTED]"}` {
		t.Errorf("unexpected JSON: %s", output)
	}

	output, err = xml.Marshal(exported{Password: secret})
	if err != nil {
		t.Fatal(err)
	}

	if string(output) != `<exported><password>[REDACTED]</password></exported>` {
		t.Errorf("unexpected XML: %s", output)
	}

	output, err = json.Marshal(map[*dockersecrets.Secret]string{&secret: "key"})
	if err != nil {
		t.Fatal(err)
	}

	if string(output) != `{"[REDACTED]":"key"}` {
		t.Errorf("unexpected JSON: %s", output)
	}
}

func TestZeroSecret(t *testing.T) {
	t.Parallel()

	var secret dockersecrets.Secret

	if secret.Reveal() != "" || len(secret.RevealRaw()) != 0 {
		t.Error("the zero secret has a value")
	}

	if fmt.Sprint(secret) != redacted {
		t.Errorf("unexpected output: %v", secret)
	}
}

func TestRevealRawCopies(t *testing.T) {
	t.Parallel()

	secret := dockersecrets.New(value)
	clear(secret.RevealRaw())

	if secret.Reveal() != value {
		t.Error("a change to the raw value changed the secret")
	}
}
