package labconfig

import (
	"bytes"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestPipeCarriesAProcessSettings(t *testing.T) {
	want := Values{
		JWTSecretVar:     strings.Repeat("s", MinSecret),
		InternalTokenVar: strings.Repeat("t", MinSecret),
		CertificateVar:   "-----BEGIN CERTIFICATE-----\nZm9v\n-----END CERTIFICATE-----\n",
		KeyVar:           "-----BEGIN PRIVATE KEY-----\nZm9v\n-----END PRIVATE KEY-----\n",
		AuthorityVar:     "-----BEGIN CERTIFICATE-----\nYmFy\n-----END CERTIFICATE-----\n",
		"ACCOUNTS_PORT":  "4101",
	}
	var pipe bytes.Buffer
	if err := ToPipe(&pipe, want); err != nil {
		t.Fatalf("ToPipe: %v", err)
	}
	got, err := FromPipe(&pipe)
	if err != nil {
		t.Fatalf("FromPipe: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the pipe's settings are\n%v\nand were expected as\n%v", got, want)
	}
	if cfg, err := Load(got); err != nil {
		t.Errorf("the settings of the pipe do not load: %v", err)
	} else if string(cfg.JWTSecret) != want[JWTSecretVar] {
		t.Error("the secret that loaded is not the one the pipe carried")
	}
}

func TestFromPipeRefusesWhatIsNotTheLaunchers(t *testing.T) {
	cases := map[string]struct {
		text string
		want string
	}{
		"empty: no launcher":           {"", "the pipe is empty"},
		"an environment's form":        {"JWT_SECRET=" + strings.Repeat("s", MinSecret) + "\n", "does not hold settings"},
		"a list":                       {"[]", "does not hold settings"},
		"a value that is not a string": {`{"JWT_SECRET":1}`, "does not hold settings"},
		"more than a pipe holds":       {`{"a":"` + strings.Repeat("x", MaxPipe) + `"}`, "more than"},
		"a reader that fails":          {},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var r io.Reader = strings.NewReader(c.text)
			if name == "a reader that fails" {
				r = io.MultiReader(strings.NewReader(`{"JWT_SECRET":"`), failing{})
			}
			got, err := FromPipe(r)
			if err == nil {
				t.Fatalf("the pipe was read as %v", got)
			}
			if c.want != "" && !strings.Contains(err.Error(), c.want) {
				t.Errorf("the error is %q, and was expected to hold %q", err, c.want)
			}
			if got != nil {
				t.Errorf("a pipe that is not the launcher's still answered %v", got)
			}
		})
	}
}

// A reader that fails after what it has.
type failing struct{}

func (failing) Read([]byte) (int, error) { return 0, errors.New("the pipe broke") }

func TestPipeReadsTheStandardInputAndRefusesWhatIsNotAPipe(t *testing.T) {
	old := os.Stdin
	t.Cleanup(func() { os.Stdin = old })

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	if err := ToPipe(w, Values{JWTSecretVar: strings.Repeat("s", MinSecret)}); err != nil {
		t.Fatal(err)
	}
	w.Close()
	os.Stdin = r
	got, err := Pipe()
	if err != nil {
		t.Fatalf("Pipe: %v", err)
	}
	if len(got) != 1 || got[JWTSecretVar] != strings.Repeat("s", MinSecret) {
		t.Errorf("the standard input's settings are %v", got)
	}

	os.Stdin = old
	pipe, err := Pipe()
	if err == nil {
		t.Errorf("a standard input that is not a pipe was read as %v", pipe)
	} else if !strings.Contains(err.Error(), "no pipe from the launcher") {
		t.Errorf("the error is %q", err)
	}
}
