package secret

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
)

const (
	redacted  = "[redacted]"
	maxLength = 1024
)

var ErrMarshal = errors.New("a secret must never be serialized")

type String struct {
	value string
}

func New(value string) String {
	return String{value: value}
}

func (s String) Reveal() string {
	return s.value
}

func (s String) IsEmpty() bool {
	return s.value == ""
}

func (s String) String() string {
	return redacted
}

func (s String) GoString() string {
	return redacted
}

func (s String) Format(state fmt.State, _ rune) {
	_, _ = state.Write([]byte(redacted))
}

func (s String) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

func (s String) MarshalJSON() ([]byte, error) {
	return nil, ErrMarshal
}

func (s String) MarshalText() ([]byte, error) {
	return nil, ErrMarshal
}

func (String) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{
		Type:        huma.TypeString,
		MinLength:   new(1),
		MaxLength:   new(maxLength),
		WriteOnly:   true,
		Description: "Write-only; stored encrypted and never returned",
	}
}

func (s *String) UnmarshalJSON(data []byte) error {
	var value string

	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	s.value = value

	return nil
}
