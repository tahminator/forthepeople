package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/publicsuffix"
	"golang.org/x/sync/singleflight"

	"github.com/tahminator/forthepeople/apps/eml/internal/sanitize"
	"github.com/tahminator/forthepeople/internal/errs"
)

const (
	senderLogoHitTTL     = 7 * 24 * time.Hour
	senderLogoMissTTL    = 12 * time.Hour
	senderLogoCacheLimit = 4096
	senderLogoLookups    = 8
	senderLogoBudget     = 20 * time.Second
	svgContentType       = "image/svg+xml"
)

var senderDomainPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)

var personalMailDomains = map[string]struct{}{
	"gmail.com": {}, "googlemail.com": {}, "outlook.com": {}, "hotmail.com": {}, "live.com": {},
	"msn.com": {}, "yahoo.com": {}, "ymail.com": {}, "icloud.com": {}, "me.com": {}, "mac.com": {},
	"aol.com": {}, "proton.me": {}, "protonmail.com": {}, "pm.me": {}, "gmx.com": {}, "gmx.net": {},
	"gmx.de": {}, "mail.com": {}, "yandex.com": {}, "yandex.ru": {}, "zoho.com": {}, "fastmail.com": {},
	"hey.com": {}, "tutanota.com": {}, "tuta.io": {}, "qq.com": {}, "163.com": {}, "naver.com": {},
}

type TXTResolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

type LogoFetcher interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

type SenderLogo struct {
	ContentType string
	Data        []byte
}

type senderLogoEntry struct {
	logo    SenderLogo
	found   bool
	expires time.Time
}

type SenderLogoService struct {
	resolver TXTResolver
	fetcher  LogoFetcher
	now      func() time.Time
	mu       sync.Mutex
	cache    map[string]senderLogoEntry
	group    singleflight.Group
	slots    chan struct{}
}

func NewSenderLogoService(resolver TXTResolver, fetcher LogoFetcher, now func() time.Time) *SenderLogoService {
	return &SenderLogoService{
		resolver: resolver,
		fetcher:  fetcher,
		now:      now,
		cache:    map[string]senderLogoEntry{},
		slots:    make(chan struct{}, senderLogoLookups),
	}
}

func NormalizeSenderDomain(raw string) (string, error) {
	name := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")

	if len(name) > 253 || !senderDomainPattern.MatchString(name) {
		return "", fmt.Errorf("%w: not a domain name", errs.ErrInvalid)
	}

	return name, nil
}

func (s *SenderLogoService) Logo(ctx context.Context, raw string) (SenderLogo, error) {
	name, err := NormalizeSenderDomain(raw)
	if err != nil {
		return SenderLogo{}, err
	}

	if entry, ok := s.cached(name); ok {
		return entryResult(entry)
	}

	result, _, _ := s.group.Do(name, func() (any, error) {
		lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), senderLogoBudget)
		defer cancel()

		select {
		case s.slots <- struct{}{}:
		case <-lookupCtx.Done():
			return senderLogoEntry{}, nil
		}

		defer func() { <-s.slots }()

		logo, found := s.lookup(lookupCtx, name)
		entry := senderLogoEntry{logo: logo, found: found, expires: s.now().Add(senderLogoMissTTL)}

		if found {
			entry.expires = s.now().Add(senderLogoHitTTL)
		}

		s.store(name, entry)

		return entry, nil
	})

	entry, _ := result.(senderLogoEntry)

	return entryResult(entry)
}

func entryResult(entry senderLogoEntry) (SenderLogo, error) {
	if !entry.found {
		return SenderLogo{}, fmt.Errorf("%w: no logo for this sender", errs.ErrNotFound)
	}

	return entry.logo, nil
}

func (s *SenderLogoService) cached(name string) (senderLogoEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.cache[name]
	if !ok || !s.now().Before(entry.expires) {
		return senderLogoEntry{}, false
	}

	return entry, true
}

func (s *SenderLogoService) store(name string, entry senderLogoEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.cache) >= senderLogoCacheLimit {
		now := s.now()

		for key, existing := range s.cache {
			if !now.Before(existing.expires) {
				delete(s.cache, key)
			}
		}
	}

	if len(s.cache) >= senderLogoCacheLimit {
		for key := range s.cache {
			delete(s.cache, key)

			break
		}
	}

	s.cache[name] = entry
}

func (s *SenderLogoService) lookup(ctx context.Context, name string) (SenderLogo, bool) {
	org, err := publicsuffix.EffectiveTLDPlusOne(name)
	if err != nil {
		org = name
	}

	if _, personal := personalMailDomains[org]; personal {
		return SenderLogo{}, false
	}

	for _, candidate := range uniqueDomains(name, org) {
		if logo, ok := s.bimiLogo(ctx, candidate); ok {
			return logo, true
		}
	}

	for _, path := range []string{"/apple-touch-icon.png", "/favicon.ico"} {
		data, err := s.fetcher.Get(ctx, "https://"+org+path)
		if err != nil {
			continue
		}

		if contentType := SniffImageType(data); contentType != "" {
			return SenderLogo{ContentType: contentType, Data: data}, true
		}
	}

	return SenderLogo{}, false
}

func uniqueDomains(name, org string) []string {
	if name == org {
		return []string{name}
	}

	return []string{name, org}
}

func (s *SenderLogoService) bimiLogo(ctx context.Context, name string) (SenderLogo, bool) {
	records, err := s.resolver.LookupTXT(ctx, "default._bimi."+name)
	if err != nil {
		return SenderLogo{}, false
	}

	location, ok := BIMILocation(records)
	if !ok {
		return SenderLogo{}, false
	}

	data, err := s.fetcher.Get(ctx, location)
	if err != nil {
		return SenderLogo{}, false
	}

	clean, err := sanitize.SVG(data)
	if err != nil {
		return SenderLogo{}, false
	}

	return SenderLogo{ContentType: svgContentType, Data: clean}, true
}

var errNoBIMI = errors.New("no bimi record")

func BIMILocation(records []string) (string, bool) {
	for _, record := range records {
		location, err := parseBIMI(record)
		if err == nil {
			return location, true
		}
	}

	return "", false
}

func parseBIMI(record string) (string, error) {
	tags := strings.Split(record, ";")
	version, _ := strings.CutPrefix(strings.TrimSpace(tags[0]), "v=")

	if !strings.EqualFold(strings.TrimSpace(version), "BIMI1") {
		return "", errNoBIMI
	}

	for _, tag := range tags[1:] {
		key, value, ok := strings.Cut(strings.TrimSpace(tag), "=")
		if !ok || !strings.EqualFold(strings.TrimSpace(key), "l") {
			continue
		}

		location := strings.TrimSpace(value)
		if strings.HasPrefix(strings.ToLower(location), "https://") {
			return location, nil
		}
	}

	return "", errNoBIMI
}
