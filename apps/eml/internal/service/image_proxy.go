package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
)

const (
	imageProxyMaxBytes  = 5 << 20
	imageProxyMaxRedirs = 3
	imageProxyUserAgent = "Mozilla/5.0 (compatible; eml-image-proxy)"
)

var proxiedImageTypes = map[string]struct{}{
	"image/png":                {},
	"image/jpeg":               {},
	"image/gif":                {},
	"image/webp":               {},
	"image/bmp":                {},
	"image/x-icon":             {},
	"image/vnd.microsoft.icon": {},
	"image/avif":               {},
}

type ProxiedImage struct {
	ContentType string
	Data        []byte
}

type ImageProxy struct {
	client *http.Client
}

func NewImageProxy(policy mail.AddressPolicy, timeout time.Duration) *ImageProxy {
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
				return fmt.Errorf("%w: too many redirects", domain.ErrInvalid)
			}

			return checkImageURL(req.URL)
		},
	}

	return &ImageProxy{client: client}
}

func checkImageURL(target *url.URL) error {
	if target.Scheme != "http" && target.Scheme != "https" {
		return fmt.Errorf("%w: only http and https images can be loaded", domain.ErrInvalid)
	}

	if target.Hostname() == "" || target.User != nil {
		return fmt.Errorf("%w: the image address is not valid", domain.ErrInvalid)
	}

	return nil
}

func (p *ImageProxy) Fetch(ctx context.Context, rawURL string) (ProxiedImage, error) {
	target, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ProxiedImage{}, fmt.Errorf("%w: the image address is not valid", domain.ErrInvalid)
	}

	if err := checkImageURL(target); err != nil {
		return ProxiedImage{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return ProxiedImage{}, fmt.Errorf("%w: the image address is not valid", domain.ErrInvalid)
	}

	request.Header.Set("User-Agent", imageProxyUserAgent)
	request.Header.Set("Accept", "image/*")

	response, err := p.client.Do(request)
	if err != nil {
		return ProxiedImage{}, fmt.Errorf("%w: the image could not be fetched", domain.ErrUnavailable)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return ProxiedImage{}, fmt.Errorf("%w: the image server answered HTTP %d", domain.ErrNotFound, response.StatusCode)
	}

	data, err := io.ReadAll(io.LimitReader(response.Body, imageProxyMaxBytes+1))
	if err != nil {
		return ProxiedImage{}, fmt.Errorf("%w: the image could not be read", domain.ErrUnavailable)
	}

	if len(data) > imageProxyMaxBytes {
		return ProxiedImage{}, fmt.Errorf("%w: the image is larger than 5 MB", domain.ErrInvalid)
	}

	contentType := SniffImageType(data)
	if contentType == "" {
		return ProxiedImage{}, fmt.Errorf("%w: the address is not an image", domain.ErrInvalid)
	}

	return ProxiedImage{ContentType: contentType, Data: data}, nil
}

func SniffImageType(data []byte) string {
	contentType, _, _ := strings.Cut(http.DetectContentType(data), ";")

	if _, ok := proxiedImageTypes[contentType]; ok {
		return contentType
	}

	return ""
}
