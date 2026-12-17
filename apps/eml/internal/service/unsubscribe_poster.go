package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/internal/errs"
)

const (
	oneClickBody         = "List-Unsubscribe=One-Click"
	oneClickMaxReadBytes = 64 << 10
	oneClickUserAgent    = "Mozilla/5.0 (compatible; eml-unsubscribe)"
)

type HTTPOneClickPoster struct {
	client *http.Client
}

func NewHTTPOneClickPoster(policy mail.AddressPolicy, timeout time.Duration) *HTTPOneClickPoster {
	dialer := mail.NewDialer(policy, timeout)

	transport := &http.Transport{
		Proxy:                  nil,
		DialContext:            dialer.DialContext,
		TLSHandshakeTimeout:    timeout,
		ResponseHeaderTimeout:  timeout,
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: 64 << 10,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	return &HTTPOneClickPoster{client: client}
}

func (p *HTTPOneClickPoster) Post(ctx context.Context, rawURL string) error {
	target, err := url.Parse(rawURL)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil {
		return fmt.Errorf("%w: one-click unsubscribe needs an https address", errs.ErrInvalid)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), strings.NewReader(oneClickBody))
	if err != nil {
		return fmt.Errorf("%w: the unsubscribe address is not valid", errs.ErrInvalid)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("User-Agent", oneClickUserAgent)

	response, err := p.client.Do(request)
	if err != nil {
		return fmt.Errorf("%w: the sender's unsubscribe service could not be reached", errs.ErrUnavailable)
	}

	defer func() { _ = response.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, oneClickMaxReadBytes))

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("%w: the sender's unsubscribe service answered %d", errs.ErrUnavailable, response.StatusCode)
	}

	return nil
}
