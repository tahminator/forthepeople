package oauth

import (
	"fmt"
	"slices"
	"strings"
)

type Scope string

type Scopes []Scope

func (s Scopes) Parse(raw string) ([]Scope, error) {
	var scopes []Scope

	for field := range strings.FieldsSeq(raw) {
		scope := Scope(field)

		if !slices.Contains(s, scope) {
			return nil, fmt.Errorf("unknown scope %q", field)
		}

		if !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}

	return s.sort(scopes), nil
}

func (s Scopes) Format(scopes []Scope) string {
	names := make([]string, 0, len(scopes))

	for _, scope := range s.sort(scopes) {
		names = append(names, string(scope))
	}

	return strings.Join(names, " ")
}

func (s Scopes) sort(scopes []Scope) []Scope {
	sorted := make([]Scope, 0, len(scopes))

	for _, scope := range s {
		if slices.Contains(scopes, scope) {
			sorted = append(sorted, scope)
		}
	}

	return sorted
}

func Subset(scopes, of []Scope) bool {
	for _, scope := range scopes {
		if !slices.Contains(of, scope) {
			return false
		}
	}

	return true
}

func Names(scopes []Scope) []string {
	names := make([]string, 0, len(scopes))

	for _, scope := range scopes {
		names = append(names, string(scope))
	}

	return names
}
