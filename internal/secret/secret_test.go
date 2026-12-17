package secret

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

const plaintext = "hunter2-app-password"

func TestStringNeverPrints(t *testing.T) {
	value := New(plaintext)

	for name, out := range map[string]string{
		"%s":  fmt.Sprintf("%s", value),
		"%v":  fmt.Sprintf("%v", value),
		"%+v": fmt.Sprintf("%+v", struct{ Password String }{value}),
		"%#v": fmt.Sprintf("%#v", value),
		"%q":  fmt.Sprintf("%q", value),
		"%x":  fmt.Sprintf("%x", value),
	} {
		if strings.Contains(out, plaintext) || strings.Contains(out, fmt.Sprintf("%x", plaintext)) {
			t.Fatalf("%s leaked the secret: %s", name, out)
		}
	}
}

func TestStringNeverLogs(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("connect", "password", New(plaintext), "account", struct{ Password String }{New(plaintext)})

	if strings.Contains(buf.String(), plaintext) {
		t.Fatalf("log leaked the secret: %s", buf.String())
	}
}

func TestStringNeverMarshals(t *testing.T) {
	_, err := json.Marshal(struct {
		Password String `json:"password"`
	}{New(plaintext)})
	if !errors.Is(err, ErrMarshal) {
		t.Fatalf("Marshal error = %v, want ErrMarshal", err)
	}
}

func TestStringUnmarshals(t *testing.T) {
	var body struct {
		Password String `json:"password"`
	}

	if err := json.Unmarshal([]byte(`{"password":"`+plaintext+`"}`), &body); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if body.Password.Reveal() != plaintext {
		t.Fatal("Unmarshal lost the value")
	}
}
