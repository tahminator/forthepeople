package sanitize

import (
	"strings"
	"testing"
)

func TestSVGRemovesDangerousMarkup(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		absent  []string
		present []string
	}{
		{
			name:    "script",
			input:   `<svg viewBox="0 0 10 10"><script>alert(1)</script><path d="M0 0h10v10z"/></svg>`,
			absent:  []string{"script", "alert"},
			present: []string{`viewBox="0 0 10 10"`, `<path d="M0 0h10v10z"></path>`},
		},
		{
			name:    "event handlers",
			input:   `<svg onload="alert(1)"><rect onclick="x()" width="5"/></svg>`,
			absent:  []string{"onload", "onclick", "alert"},
			present: []string{`<rect width="5"></rect>`},
		},
		{
			name:    "external references",
			input:   `<svg xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="https://evil.test/a.svg#x"/><use href="#local"/><image href="https://evil.test/a.png"/></svg>`,
			absent:  []string{"evil.test", "<image"},
			present: []string{`<use xlink:href="#local"></use>`},
		},
		{
			name:    "foreign object",
			input:   `<svg><foreignObject><div xmlns="http://www.w3.org/1999/xhtml"><iframe src="x"/></div></foreignObject><circle r="2"/></svg>`,
			absent:  []string{"foreignObject", "iframe", "div"},
			present: []string{`<circle r="2"></circle>`},
		},
		{
			name:    "css urls",
			input:   `<svg><style>.a{fill:url(https://evil.test/x)}</style><style>.b{fill:url(#g)}</style><rect style="background:url(//evil.test)" fill="url(#g)"/></svg>`,
			absent:  []string{"evil.test"},
			present: []string{`.b{fill:url(#g)}`, `fill="url(#g)"`},
		},
		{
			name:    "doctype entities",
			input:   `<?xml version="1.0"?><!DOCTYPE svg [<!ENTITY x "boom">]><svg><title>t</title><g fill="#fff"/></svg>`,
			absent:  []string{"DOCTYPE", "ENTITY", "<title"},
			present: []string{`<g fill="#fff"></g>`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := SVG([]byte(tt.input))
			if err != nil {
				t.Fatalf("SVG() error = %v", err)
			}

			got := string(out)

			if !strings.HasPrefix(got, `<svg xmlns="http://www.w3.org/2000/svg"`) {
				t.Errorf("output does not start with an svg root: %s", got)
			}

			for _, s := range tt.absent {
				if strings.Contains(got, s) {
					t.Errorf("output contains %q: %s", s, got)
				}
			}

			for _, s := range tt.present {
				if !strings.Contains(got, s) {
					t.Errorf("output lacks %q: %s", s, got)
				}
			}
		})
	}
}

func TestSVGRejectsNonSVG(t *testing.T) {
	for _, input := range []string{`<html><body/></html>`, `not xml`, ``, `<svg><g></svg>`, `<svg/><svg/>`} {
		if _, err := SVG([]byte(input)); err == nil {
			t.Errorf("SVG(%q) succeeded, want error", input)
		}
	}
}
