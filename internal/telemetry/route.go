package telemetry

import "strings"

type Route string

const RouteUnmatched Route = "unmatched"

func RouteOf(pattern string) Route {
	if pattern == "" {
		return RouteUnmatched
	}

	return Route(pattern)
}

func (r Route) String() string {
	return string(r)
}

type RepositoryMethod string

const RepositoryMethodOther RepositoryMethod = "other"

func (m RepositoryMethod) String() string {
	return string(m)
}

func repositoryMethodOf(function string, packages []string) (RepositoryMethod, bool) {
	var rest string

	for _, pkg := range packages {
		if trimmed, ok := strings.CutPrefix(function, pkg+"."); ok {
			rest = trimmed

			break
		}
	}

	if rest == "" {
		return "", false
	}

	parts := strings.Split(rest, ".")
	if len(parts) < 2 || strings.HasPrefix(parts[1], "func") {
		return "", false
	}

	receiver := strings.TrimSuffix(strings.TrimPrefix(parts[0], "(*"), ")")

	return RepositoryMethod(receiver + "." + parts[1]), true
}
