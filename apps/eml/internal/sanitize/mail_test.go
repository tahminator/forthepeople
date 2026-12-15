package sanitize

import (
	"reflect"
	"strings"
	"testing"
)

func resolver(id string) (string, bool) {
	if id == "logo@x" {
		return "/api/messages/m1/attachments/a1", true
	}

	return "", false
}

func proxy(remote string) string {
	return "/api/image-proxy?url=" + remote + "&message=m1"
}

func TestMailRemovesDangerousMarkup(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		absent  []string
		present []string
	}{
		{
			name:    "script",
			input:   `<p>hi</p><script>alert(1)</script>`,
			absent:  []string{"script", "alert"},
			present: []string{"<p>hi</p>"},
		},
		{
			name:    "event handlers",
			input:   `<p onclick="x()" onmouseover="y()">hi</p><img src="https://a.example/i.png" onerror="z()">`,
			absent:  []string{"onclick", "onmouseover", "onerror", "x()"},
			present: []string{"hi"},
		},
		{
			name:   "javascript link",
			input:  `<a href="javascript:alert(1)">x</a><a href="JaVaScRiPt:alert(1)">y</a>`,
			absent: []string{"javascript", "alert"},
		},
		{
			name:   "encoded javascript link",
			input:  `<a href="jav&#x09;ascript:alert(1)">x</a><a href="&#106;avascript:alert(1)">y</a>`,
			absent: []string{"ascript", "alert"},
		},
		{
			name:   "data link",
			input:  `<a href="data:text/html,<script>alert(1)</script>">x</a>`,
			absent: []string{"data:", "alert"},
		},
		{
			name:   "relative link",
			input:  `<a href="/api/sync">x</a><a href="//evil.example/x">y</a>`,
			absent: []string{`href="/api`, `href="//evil`},
		},
		{
			name:   "forms",
			input:  `<form action="https://evil.example" method="post"><input name="p" type="password"><button>go</button><textarea>t</textarea><select><option>o</option></select></form>`,
			absent: []string{"<form", "<input", "<button", "<textarea", "<select", "evil.example", "password"},
		},
		{
			name:   "iframe object embed",
			input:  `<iframe src="https://evil.example"></iframe><object data="x"></object><embed src="x"><applet code="x"></applet>`,
			absent: []string{"iframe", "object", "embed", "applet", "evil.example"},
		},
		{
			name:   "meta base link style",
			input:  `<html><head><meta http-equiv="refresh" content="0;url=https://evil.example"><base href="https://evil.example/"><link rel="stylesheet" href="https://evil.example/a.css"><style>body{background:url(https://evil.example/x)}</style></head><body><p>ok</p></body></html>`,
			absent: []string{"meta", "base", "<link", "<style", "evil.example", "refresh", "background"},
			present: []string{
				"<p>ok</p>",
			},
		},
		{
			name:   "svg and math",
			input:  `<svg onload="alert(1)"><script>alert(2)</script><a xlink:href="javascript:alert(3)"><text>x</text></a></svg><math><mi>y</mi></math>`,
			absent: []string{"svg", "onload", "alert", "xlink", "math", "<text"},
		},
		{
			name:   "css expression and url",
			input:  `<div style="width:expression(alert(1));background:url(https://evil.example/x);color:red">x</div>`,
			absent: []string{"expression", "url(", "evil.example", "background"},
			present: []string{
				`color: red`,
			},
		},
		{
			name:   "css escaped url",
			input:  `<div style="background:u\72l(https://evil.example/x);color:red">x</div>`,
			absent: []string{"evil.example", "background", "\\"},
		},
		{
			name:   "css import and behavior",
			input:  `<p style="behavior:url(x.htc);-moz-binding:url(x);color:blue;@import 'x'">x</p>`,
			absent: []string{"behavior", "binding", "import", "url"},
		},
		{
			name:   "css position fixed",
			input:  `<div style="position:fixed;top:0;left:0;z-index:99999;color:green">x</div>`,
			absent: []string{"position", "z-index", "top:0"},
			present: []string{
				"color: green",
			},
		},
		{
			name:   "comments and conditional",
			input:  `<!--[if mso]><script>alert(1)</script><![endif]--><p>x</p><!-- hidden -->`,
			absent: []string{"<!--", "alert", "hidden"},
		},
		{
			name:   "mutation xss noscript",
			input:  `<noscript><p title="</noscript><img src=x onerror=alert(1)>">x</p></noscript>`,
			absent: []string{"onerror", "alert"},
		},
		{
			name:   "svg namespace confusion",
			input:  `<svg></p><style><a id="</style><img src=1 onerror=alert(1)>">`,
			absent: []string{"onerror", "alert", "<style"},
		},
		{
			name:   "class and id dropped",
			input:  `<div id="app" class="admin" name="x">x</div>`,
			absent: []string{"id=", "class=", "name="},
		},
		{
			name:   "srcset and lowsrc",
			input:  `<img src="https://a.example/1.png" srcset="https://b.example/2.png 2x" lowsrc="https://c.example/3.png">`,
			absent: []string{"srcset", "lowsrc", "b.example", "c.example"},
		},
		{
			name:   "background attribute",
			input:  `<table background="https://evil.example/x.png"><tr><td background="https://evil.example/y.png">x</td></tr></table>`,
			absent: []string{"background", "evil.example"},
		},
		{
			name:   "data image blocked",
			input:  `<img src="data:image/svg+xml;base64,PHN2ZyBvbmxvYWQ9YWxlcnQoMSk+">`,
			absent: []string{"data:", "src="},
		},
		{
			name:   "video audio",
			input:  `<video src="https://evil.example/v" poster="https://evil.example/p"></video><audio src="https://evil.example/a"></audio>`,
			absent: []string{"video", "audio", "evil.example"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Mail(tt.input, MailOptions{ResolveContentID: resolver, ProxyImage: proxy}).HTML
			lower := strings.ToLower(got)

			for _, absent := range tt.absent {
				if strings.Contains(lower, strings.ToLower(absent)) {
					t.Errorf("output contains %q: %s", absent, got)
				}
			}

			for _, present := range tt.present {
				if !strings.Contains(got, present) {
					t.Errorf("output lacks %q: %s", present, got)
				}
			}
		})
	}
}

func TestMailKeepsFormatting(t *testing.T) {
	input := `<table width="600" cellpadding="0" bgcolor="#ffffff"><tr><td align="center" style="font-family:Arial, sans-serif;font-size:14px;color:#333;padding:10px 20px;border:1px solid #ccc"><b>Hello</b> <i>there</i><br><font color="red" size="3">x</font></td></tr></table><blockquote>q</blockquote><ul><li>one</li></ul>`

	got := Mail(input, MailOptions{}).HTML

	for _, want := range []string{
		`<table width="600" cellpadding="0" bgcolor="#ffffff">`,
		`align="center"`,
		`font-family: Arial, sans-serif`,
		`font-size: 14px`,
		`color: #333`,
		`padding: 10px 20px`,
		`border: 1px solid #ccc`,
		`<b>Hello</b>`,
		`<font color="red" size="3">`,
		`<blockquote>q</blockquote>`,
		`<li>one</li>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q: %s", want, got)
		}
	}
}

func TestMailLinks(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "https gets target and rel",
			input: `<a href="https://example.com/x?a=1&b=2">x</a>`,
			want:  `<a href="https://example.com/x?a=1&amp;b=2" target="_blank" rel="noopener noreferrer">x</a>`,
		},
		{
			name:  "existing target and rel replaced",
			input: `<a href="https://example.com" target="_top" rel="opener">x</a>`,
			want:  `<a href="https://example.com" target="_blank" rel="noopener noreferrer">x</a>`,
		},
		{
			name:  "mailto kept",
			input: `<a href="mailto:ada@example.com">x</a>`,
			want:  `<a href="mailto:ada@example.com" target="_blank" rel="noopener noreferrer">x</a>`,
		},
		{
			name:  "tel kept",
			input: `<a href="tel:+15551234">x</a>`,
			want:  `<a href="tel:+15551234" target="_blank" rel="noopener noreferrer">x</a>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mail(tt.input, MailOptions{}).HTML; got != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestMailImages(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		options    MailOptions
		want       string
		wantRemote []string
	}{
		{
			name:    "cid rewritten",
			input:   `<img src="cid:logo@x" alt="logo">`,
			options: MailOptions{ResolveContentID: resolver},
			want:    `<img alt="logo" src="/api/messages/m1/attachments/a1"/>`,
		},
		{
			name:    "cid with brackets and case",
			input:   `<img src="CID:<logo@x>">`,
			options: MailOptions{ResolveContentID: resolver},
			want:    `<img src="/api/messages/m1/attachments/a1"/>`,
		},
		{
			name:    "unknown cid dropped",
			input:   `<img src="cid:other@x">`,
			options: MailOptions{ResolveContentID: resolver},
			want:    ``,
		},
		{
			name:       "remote blocked",
			input:      `<img src="https://tracker.example/p.gif" width="1" height="1">`,
			options:    MailOptions{},
			want:       `<img width="1" height="1"/>`,
			wantRemote: []string{"https://tracker.example/p.gif"},
		},
		{
			name:       "remote proxied",
			input:      `<img src="https://cdn.example/a.png"><img src="https://cdn.example/a.png"><img src="http://cdn.example/b.png">`,
			options:    MailOptions{ProxyImage: proxy},
			want:       `<img src="/api/image-proxy?url=https://cdn.example/a.png&amp;message=m1"/><img src="/api/image-proxy?url=https://cdn.example/a.png&amp;message=m1"/><img src="/api/image-proxy?url=http://cdn.example/b.png&amp;message=m1"/>`,
			wantRemote: []string{"https://cdn.example/a.png", "http://cdn.example/b.png"},
		},
		{
			name:    "relative and protocol relative sources dropped",
			input:   `<img src="/api/threads"><img src="//evil.example/x.png"><img src="x.png">`,
			options: MailOptions{ResolveContentID: resolver, ProxyImage: proxy},
			want:    ``,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Mail(tt.input, tt.options)

			if got.HTML != tt.want {
				t.Errorf("html:\n got %s\nwant %s", got.HTML, tt.want)
			}

			if !reflect.DeepEqual(got.RemoteImages, tt.wantRemote) {
				t.Errorf("remote images: got %v, want %v", got.RemoteImages, tt.wantRemote)
			}

			if got.HasRemoteImages() != (len(tt.wantRemote) > 0) {
				t.Errorf("HasRemoteImages = %v", got.HasRemoteImages())
			}
		})
	}
}

func TestRemoteImageURLs(t *testing.T) {
	input := `<img src="cid:a"><img src="https://a.example/1.png"><img src="https://a.example/1.png"><img src="/local.png"><img src="http://b.example/2.gif"><p><a href="https://c.example">x</a></p>`

	want := []string{"https://a.example/1.png", "http://b.example/2.gif"}

	if got := RemoteImageURLs(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	if got := RemoteImageURLs(""); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func TestMailEmptyAndFragments(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "text only", input: "hello", want: "hello"},
		{name: "fragment", input: "<p>one</p><p>two</p>", want: "<p>one</p><p>two</p>"},
		{name: "unclosed", input: "<b>bold <i>both", want: "<b>bold <i>both</i></b>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Mail(tt.input, MailOptions{}).HTML; got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
