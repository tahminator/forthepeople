package catalog

import (
	"strings"
	"testing"
)

func TestEveryScopeBelongsToItsAppAndOneResource(t *testing.T) {
	seen := map[string]string{}

	for _, app := range Apps() {
		for _, resource := range app.Resources {
			if !strings.HasPrefix(resource.Path, "/") || len(resource.Scopes) == 0 {
				t.Errorf("%s %q: bad resource", app.ID, resource.Path)
			}

			required := false

			for _, scope := range resource.Scopes {
				if !strings.HasPrefix(string(scope), app.ID+":") {
					t.Errorf("%s: scope %s isn't prefixed with the app", app.ID, scope)
				}

				if other, ok := seen[string(scope)]; ok {
					t.Errorf("%s: scope %s also in %s", app.ID, scope, other)
				}

				seen[string(scope)] = app.ID + resource.Path
				required = required || scope == resource.Required
			}

			if !required {
				t.Errorf("%s %s: required scope %s isn't one of its scopes", app.ID, resource.Path, resource.Required)
			}
		}
	}
}
