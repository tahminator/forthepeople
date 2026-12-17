package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/metrics"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/ratelimit"
	"github.com/tahminator/forthepeople/internal/users"
)

type fakePoster struct {
	err    error
	posted []string
}

func (f *fakePoster) Post(_ context.Context, rawURL string) error {
	f.posted = append(f.posted, rawURL)

	return f.err
}

type activeOpener struct {
	provider *fakeMailProvider
	status   domain.MailboxStatus
}

func (o activeOpener) Open(_ context.Context, _ users.User, id uuid.UUID) (OpenMailbox, error) {
	return o.For(domain.Mailbox{ID: id, Email: "me@example.test", Status: o.status})
}

func (o activeOpener) For(mailbox domain.Mailbox) (OpenMailbox, error) {
	return OpenMailbox{Mailbox: mailbox, Provider: o.provider}, nil
}

type unsubscribeHarness struct {
	service  *UnsubscribeService
	provider *fakeMailProvider
	poster   *fakePoster
	limits   *fakeRateLimits
	message  uuid.UUID
}

func newUnsubscribeHarness(list *domain.ListUnsubscribe, status domain.MailboxStatus) *unsubscribeHarness {
	messageID := uuid.New()
	provider := &fakeMailProvider{body: mail.RemoteBody{Unsubscribe: list}}
	poster := &fakePoster{}
	limits := &fakeRateLimits{hit: ratelimit.Hit{Hits: 1}}

	service := NewUnsubscribeService(UnsubscribeDependencies{
		Access:   activeOpener{provider: provider, status: status},
		Messages: &draftMemMessages{message: domain.MessageWithLocations{Message: domain.Message{ID: messageID, MailboxID: uuid.New()}}},
		Folders:  draftFolders{},
		Poster:   poster,
		Limiter:  ratelimit.NewLimiter(limits),
		Recorder: metrics.Noop{},
		Now:      func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})

	return &unsubscribeHarness{service: service, provider: provider, poster: poster, limits: limits, message: messageID}
}

func ptr(value string) *string {
	return &value
}

func TestUnsubscribeOneClick(t *testing.T) {
	h := newUnsubscribeHarness(&domain.ListUnsubscribe{OneClickURL: ptr("https://list.example.test/u"), Mail: &domain.UnsubscribeMail{Address: "leave@list.example.test"}}, domain.MailboxStatusActive)

	result, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message)
	if err != nil {
		t.Fatal(err)
	}

	if result.Method != domain.UnsubscribeOneClick || !result.Completed || len(h.provider.sent) != 0 || !slices.Equal(h.poster.posted, []string{"https://list.example.test/u"}) {
		t.Errorf("result = %+v sent = %v posted = %v", result, h.provider.sent, h.poster.posted)
	}
}

func TestUnsubscribeFallsBackToEmailWhenOneClickFails(t *testing.T) {
	h := newUnsubscribeHarness(&domain.ListUnsubscribe{
		OneClickURL: ptr("https://list.example.test/u"),
		Mail:        &domain.UnsubscribeMail{Address: "leave@list.example.test", Subject: "unsubscribe 42", Body: "please <remove>\nme"},
	}, domain.MailboxStatusActive)
	h.poster.err = errs.ErrUnavailable

	result, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message)
	if err != nil {
		t.Fatal(err)
	}

	if result.Method != domain.UnsubscribeEmail || !result.Completed || result.Email == nil || *result.Email != "leave@list.example.test" {
		t.Fatalf("result = %+v", result)
	}

	if len(h.provider.sent) != 1 {
		t.Fatalf("sent = %v", h.provider.sent)
	}

	sent := h.provider.sent[0]
	if len(sent.To) != 1 || sent.To[0].Email != "leave@list.example.test" || len(sent.Cc)+len(sent.Bcc) != 0 || sent.From.Email != "me@example.test" ||
		sent.Subject != "unsubscribe 42" || sent.Text != "please <remove>\nme" || sent.HTML != "<p>please &lt;remove&gt;<br>me</p>" || len(sent.Folders) != 1 {
		t.Errorf("sent = %+v", sent)
	}

	if len(h.limits.hits) != 1 || !strings.HasPrefix(h.limits.hits[0], "send:") {
		t.Errorf("hits = %v", h.limits.hits)
	}
}

func TestUnsubscribeEmailIsRateLimitedAndNeedsActiveMailbox(t *testing.T) {
	list := &domain.ListUnsubscribe{Mail: &domain.UnsubscribeMail{Address: "leave@list.example.test"}}

	h := newUnsubscribeHarness(list, domain.MailboxStatusActive)
	h.limits.hit = ratelimit.Hit{Hits: sendLimit.Max + 1, RetryAfter: time.Minute}

	var throttled *errs.ThrottledError
	if _, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message); !errors.As(err, &throttled) || len(h.provider.sent) != 0 {
		t.Errorf("throttled err = %v sent = %v", err, h.provider.sent)
	}

	h = newUnsubscribeHarness(list, domain.MailboxStatusNeedsReauth)

	if _, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message); !errors.Is(err, errs.ErrReauthRequired) || len(h.provider.sent) != 0 {
		t.Errorf("reauth err = %v sent = %v", err, h.provider.sent)
	}

	h = newUnsubscribeHarness(list, domain.MailboxStatusActive)
	h.provider.sendErr = mail.ErrUnavailable

	if _, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message); !errors.Is(err, errs.ErrUnavailable) || len(h.limits.released) != 1 {
		t.Errorf("send err = %v released = %v", err, h.limits.released)
	}
}

func TestUnsubscribeLinkAndNone(t *testing.T) {
	h := newUnsubscribeHarness(&domain.ListUnsubscribe{OneClickURL: ptr("https://list.example.test/u"), URL: ptr("https://list.example.test/u")}, domain.MailboxStatusActive)
	h.poster.err = errs.ErrUnavailable

	result, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message)
	if err != nil || result.Method != domain.UnsubscribeLink || result.Completed || result.URL == nil {
		t.Errorf("link result = %+v err = %v", result, err)
	}

	h = newUnsubscribeHarness(&domain.ListUnsubscribe{OneClickURL: ptr("https://list.example.test/u")}, domain.MailboxStatusActive)
	h.poster.err = errs.ErrUnavailable

	if _, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("one-click only err = %v", err)
	}

	h = newUnsubscribeHarness(nil, domain.MailboxStatusActive)

	if _, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, h.message); !errors.Is(err, errs.ErrInvalid) {
		t.Errorf("none err = %v", err)
	}

	if _, err := h.service.Unsubscribe(context.Background(), users.User{ID: uuid.New()}, uuid.New()); !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("other message err = %v", err)
	}
}

func TestHTTPOneClickPoster(t *testing.T) {
	var got struct {
		method, contentType, body, cookie string
	}

	status := http.StatusOK

	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got.method, got.contentType, got.body, got.cookie = r.Method, r.Header.Get("Content-Type"), string(body), r.Header.Get("Cookie")

		if status == http.StatusFound {
			http.Redirect(w, r, "https://elsewhere.example.test/", status)

			return
		}

		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)

	poster := NewHTTPOneClickPoster(func(netip.Addr) bool { return true }, 5*time.Second)
	poster.client.Transport.(*http.Transport).TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig

	if err := poster.Post(context.Background(), server.URL+"/u?id=1"); err != nil {
		t.Fatal(err)
	}

	if got.method != http.MethodPost || got.contentType != "application/x-www-form-urlencoded" || got.body != "List-Unsubscribe=One-Click" || got.cookie != "" {
		t.Errorf("request = %+v", got)
	}

	status = http.StatusFound

	if err := poster.Post(context.Background(), server.URL+"/u"); err != nil {
		t.Errorf("redirect err = %v", err)
	}

	status = http.StatusInternalServerError

	if err := poster.Post(context.Background(), server.URL+"/u"); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("server error err = %v", err)
	}

	for _, bad := range []string{"http://list.example.test/u", "https://someone@list.example.test/u", "mailto:a@b.test"} {
		if err := poster.Post(context.Background(), bad); !errors.Is(err, errs.ErrInvalid) {
			t.Errorf("%s err = %v", bad, err)
		}
	}

	blocked := NewHTTPOneClickPoster(func(netip.Addr) bool { return false }, time.Second)
	if err := blocked.Post(context.Background(), server.URL+"/u"); !errors.Is(err, errs.ErrUnavailable) {
		t.Errorf("private address err = %v", err)
	}
}
