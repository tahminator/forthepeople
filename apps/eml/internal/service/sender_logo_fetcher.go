package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/internal/errs"
)

const senderLogoMaxBytes = 1 << 20

type HTTPLogoFetcher struct {
	client *http.Client
}

func NewHTTPLogoFetcher(policy mail.AddressPolicy, timeout time.Duration) *HTTPLogoFetcher {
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
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > imageProxyMaxRedirs {
				return fmt.Errorf("%w: too many redirects", errs.ErrInvalid)
			}

			return checkLogoURL(req.URL)
		},
	}

	return &HTTPLogoFetcher{client: client}
}

func checkLogoURL(target *url.URL) error {
	if target.Scheme != "https" || target.Hostname() == "" || target.User != nil {
		return fmt.Errorf("%w: logos load only over https", errs.ErrInvalid)
	}

	return nil
}

func (f *HTTPLogoFetcher) Get(ctx context.Context, rawURL string) ([]byte, error) {
	target, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("%w: the logo address is not valid", errs.ErrInvalid)
	}

	if err := checkLogoURL(target); err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: the logo address is not valid", errs.ErrInvalid)
	}

	request.Header.Set("User-Agent", imageProxyUserAgent)
	request.Header.Set("Accept", "image/svg+xml,image/*")

	response, err := f.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("%w: the logo could not be fetched", errs.ErrUnavailable)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: the logo server answered HTTP %d", errs.ErrNotFound, response.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, senderLogoMaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: the logo could not be read", errs.ErrUnavailable)
	}

	if len(data) > senderLogoMaxBytes {
		return nil, fmt.Errorf("%w: the logo is larger than 1 MB", errs.ErrInvalid)
	}

	return data, nil
}
