package sanitize

import "testing"

func TestComposed(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "composer formatting is kept",
			in:   "<p>Hi <b>Bob</b>, <i>see</i> <u>this</u></p><ul><li>one</li></ul><ol><li>two</li></ol><div>x<br></div>",
			want: "<p>Hi <b>Bob</b>, <i>see</i> <u>this</u></p><ul><li>one</li></ul><ol><li>two</li></ol><div>x<br></div>",
		},
		{
			name: "web and mail links are kept",
			in:   `<a href="https://example.com/a">a</a> <a href="mailto:bob@example.com">b</a>`,
			want: `<a href="https://example.com/a">a</a> <a href="mailto:bob@example.com">b</a>`,
		},
		{
			name: "script links lose their href",
			in:   `<a href="javascript:alert(1)">x</a>`,
			want: "x",
		},
		{
			name: "relative links lose their href",
			in:   `<a href="/settings">x</a>`,
			want: "x",
		},
		{
			name: "scripts, styles and handlers are removed",
			in:   `<p onclick="steal()" style="color:red">hi</p><script>steal()</script><style>p{}</style>`,
			want: "<p>hi</p>",
		},
		{
			name: "images and frames are removed",
			in:   `<img src="https://tracker.example/p.gif"><iframe src="https://example.com"></iframe>ok`,
			want: "ok",
		},
		{
			name: "quoted original keeps its structure",
			in:   `<blockquote><table><tbody><tr><td><strong>Total</strong></td></tr></tbody></table></blockquote>`,
			want: `<blockquote><table><tbody><tr><td><strong>Total</strong></td></tr></tbody></table></blockquote>`,
		},
		{
			name: "form controls are removed",
			in:   `<form action="https://evil.example"><input name="password"></form>text`,
			want: "text",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Composed(tc.in); got != tc.want {
				t.Errorf("Composed(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
