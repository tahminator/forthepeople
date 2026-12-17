package service_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/service"
	"github.com/tahminator/forthepeople/internal/errs"
)

const pngHeader = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"

type fakeTXT map[string][]string

func (f fakeTXT) LookupTXT(_ context.Context, name string) ([]string, error) {
	records, ok := f[name]
	if !ok {
		return nil, errors.New("no such host")
	}

	return records, nil
}

type fakeLogoFetcher struct {
	mu    sync.Mutex
	files map[string]string
	calls []string
}

func (f *fakeLogoFetcher) Get(_ context.Context, url string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.calls = append(f.calls, url)

	data, ok := f.files[url]
	if !ok {
		return nil, errs.ErrNotFound
	}

	return []byte(data), nil
}

func TestSenderLogo(t *testing.T) {
	svg := `<svg viewBox="0 0 1 1"><script>x</script><path d="M0 0"/></svg>`

	tests := []struct {
		name        string
		domain      string
		txt         fakeTXT
		files       map[string]string
		contentType string
		contains    string
		err         error
	}{
		{
			name:        "bimi on the sender domain",
			domain:      "Example.com.",
			txt:         fakeTXT{"default._bimi.example.com": {"v=BIMI1; l=https://cdn.example.com/logo.svg; a="}},
			files:       map[string]string{"https://cdn.example.com/logo.svg": svg},
			contentType: "image/svg+xml",
			contains:    `<path d="M0 0"></path>`,
		},
		{
			name:        "bimi on the organizational domain",
			domain:      "email.shop.co.uk",
			txt:         fakeTXT{"default._bimi.shop.co.uk": {"spf junk", "v=BIMI1;l=https://shop.co.uk/b.svg"}},
			files:       map[string]string{"https://shop.co.uk/b.svg": svg},
			contentType: "image/svg+xml",
		},
		{
			name:        "favicon fallback",
			domain:      "news.example.org",
			txt:         fakeTXT{"default._bimi.example.org": {"v=BIMI1; l=http://insecure.test/x.svg"}},
			files:       map[string]string{"https://example.org/favicon.ico": "\x00\x00\x01\x00\x01\x00"},
			contentType: "image/x-icon",
		},
		{
			name:        "touch icon preferred",
			domain:      "example.net",
			files:       map[string]string{"https://example.net/apple-touch-icon.png": pngHeader, "https://example.net/favicon.ico": "\x00\x00\x01\x00"},
			contentType: "image/png",
		},
		{
			name:   "html instead of an image",
			domain: "example.io",
			files:  map[string]string{"https://example.io/favicon.ico": "<html>404</html>"},
			err:    errs.ErrNotFound,
		},
		{
			name:   "personal mail provider",
			domain: "gmail.com",
			txt:    fakeTXT{"default._bimi.gmail.com": {"v=BIMI1; l=https://gmail.com/x.svg"}},
			files:  map[string]string{"https://gmail.com/x.svg": svg},
			err:    errs.ErrNotFound,
		},
		{
			name:   "not a domain",
			domain: "../etc/passwd",
			err:    errs.ErrInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fetcher := &fakeLogoFetcher{files: tt.files}
			logos := service.NewSenderLogoService(tt.txt, fetcher, time.Now)

			logo, err := logos.Logo(t.Context(), tt.domain)
			if tt.err != nil {
				if !errors.Is(err, tt.err) {
					t.Fatalf("Logo() error = %v, want %v", err, tt.err)
				}

				return
			}

			if err != nil {
				t.Fatalf("Logo() error = %v", err)
			}

			if logo.ContentType != tt.contentType {
				t.Errorf("ContentType = %q, want %q", logo.ContentType, tt.contentType)
			}

			if strings.Contains(string(logo.Data), "script") {
				t.Errorf("logo was not sanitized: %s", logo.Data)
			}

			if tt.contains != "" && !strings.Contains(string(logo.Data), tt.contains) {
				t.Errorf("logo lacks %q: %s", tt.contains, logo.Data)
			}
		})
	}
}

func TestSenderLogoCachesHitsAndMisses(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	fetcher := &fakeLogoFetcher{files: map[string]string{"https://hit.com/apple-touch-icon.png": pngHeader}}
	logos := service.NewSenderLogoService(fakeTXT{}, fetcher, func() time.Time { return now })

	for range 3 {
		if _, err := logos.Logo(t.Context(), "hit.com"); err != nil {
			t.Fatalf("Logo(hit.com) error = %v", err)
		}

		if _, err := logos.Logo(t.Context(), "miss.com"); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("Logo(miss.com) error = %v", err)
		}
	}

	if len(fetcher.calls) != 3 {
		t.Fatalf("fetch calls = %v, want one for the hit and two for the miss", fetcher.calls)
	}

	now = now.Add(13 * time.Hour)

	_, _ = logos.Logo(t.Context(), "hit.com")
	_, _ = logos.Logo(t.Context(), "miss.com")

	if len(fetcher.calls) != 5 {
		t.Fatalf("fetch calls = %v, want the expired miss looked up again", fetcher.calls)
	}
}
