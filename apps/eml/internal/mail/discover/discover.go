package discover

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

const ispdbURL = "https://autoconfig.thunderbird.net/v1.1/"

var googleMXSuffixes = []string{".google.com", ".googlemail.com"}

var googleIMAPHosts = []string{"imap.gmail.com", "imap.googlemail.com"}

type Resolver interface {
	LookupMX(ctx context.Context, name string) ([]*net.MX, error)
	LookupSRV(ctx context.Context, service, proto, name string) (string, []*net.SRV, error)
}

type Fetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

type Discoverer struct {
	resolver Resolver
	fetcher  Fetcher
}

func New(resolver Resolver, fetcher Fetcher) *Discoverer {
	return &Discoverer{resolver: resolver, fetcher: fetcher}
}

func (d *Discoverer) Discover(ctx context.Context, email string) (domain.MailboxDiscovery, error) {
	address, err := parseAddress(email)
	if err != nil {
		return domain.MailboxDiscovery{}, err
	}

	if d.googleMX(ctx, address.domain) {
		return domain.MailboxDiscovery{Google: true, Username: address.email, Source: domain.DiscoverySourceMX}, nil
	}

	if result, ok := d.servers(ctx, address); ok {
		if slices.Contains(googleIMAPHosts, result.IMAP.Host) {
			return domain.MailboxDiscovery{Google: true, Username: address.email, Source: result.Source}, nil
		}

		return result, nil
	}

	return domain.MailboxDiscovery{
		Username: address.email,
		IMAP:     domain.ServerSettings{Host: "imap." + address.domain, Port: 993, Security: domain.ConnectionSecurityTLS},
		SMTP:     domain.ServerSettings{Host: "smtp." + address.domain, Port: 465, Security: domain.ConnectionSecurityTLS},
		Source:   domain.DiscoverySourceGuess,
	}, nil
}

func (d *Discoverer) servers(ctx context.Context, address emailAddress) (domain.MailboxDiscovery, bool) {
	for _, configURL := range []string{
		"https://autoconfig." + address.domain + "/mail/config-v1.1.xml?emailaddress=" + url.QueryEscape(address.email),
		"https://" + address.domain + "/.well-known/autoconfig/mail/config-v1.1.xml",
	} {
		if result, ok := d.autoconfig(ctx, configURL, address); ok {
			result.Source = domain.DiscoverySourceAutoconfig

			return result, true
		}
	}

	if result, ok := d.autoconfig(ctx, ispdbURL+address.domain, address); ok {
		result.Source = domain.DiscoverySourceISPDB

		return result, true
	}

	return d.srv(ctx, address)
}

func (d *Discoverer) googleMX(ctx context.Context, domainName string) bool {
	records, err := d.resolver.LookupMX(ctx, domainName)
	if err != nil {
		return false
	}

	for _, record := range records {
		host := strings.ToLower(strings.TrimSuffix(record.Host, "."))

		for _, suffix := range googleMXSuffixes {
			if strings.HasSuffix(host, suffix) || host == strings.TrimPrefix(suffix, ".") {
				return true
			}
		}
	}

	return false
}

func (d *Discoverer) autoconfig(ctx context.Context, url string, address emailAddress) (domain.MailboxDiscovery, bool) {
	body, err := d.fetcher.Fetch(ctx, url)
	if err != nil {
		return domain.MailboxDiscovery{}, false
	}

	return parseAutoconfig(body, address)
}

func (d *Discoverer) srv(ctx context.Context, address emailAddress) (domain.MailboxDiscovery, bool) {
	imapServer, ok := d.lookupSRV(ctx, "imaps", address.domain, domain.ConnectionSecurityTLS)
	if !ok {
		return domain.MailboxDiscovery{}, false
	}

	smtpServer, ok := d.lookupSRV(ctx, "submissions", address.domain, domain.ConnectionSecurityTLS)
	if !ok {
		smtpServer, ok = d.lookupSRV(ctx, "submission", address.domain, domain.ConnectionSecurityStartTLS)
	}

	if !ok {
		return domain.MailboxDiscovery{}, false
	}

	return domain.MailboxDiscovery{Username: address.email, IMAP: imapServer, SMTP: smtpServer, Source: domain.DiscoverySourceSRV}, true
}

func (d *Discoverer) lookupSRV(ctx context.Context, service, domainName string, security domain.ConnectionSecurity) (domain.ServerSettings, bool) {
	_, records, err := d.resolver.LookupSRV(ctx, service, "tcp", domainName)
	if err != nil {
		return domain.ServerSettings{}, false
	}

	for _, record := range records {
		host := strings.TrimSuffix(record.Target, ".")

		if host == "" || record.Port == 0 {
			continue
		}

		return domain.ServerSettings{Host: host, Port: int(record.Port), Security: security}, true
	}

	return domain.ServerSettings{}, false
}

type emailAddress struct {
	email     string
	localPart string
	domain    string
}

func parseAddress(raw string) (emailAddress, error) {
	email := strings.TrimSpace(raw)
	localPart, domainName, ok := strings.Cut(email, "@")

	if !ok || localPart == "" || domainName == "" || strings.ContainsAny(domainName, "@/?#:% ") || !strings.Contains(domainName, ".") {
		return emailAddress{}, fmt.Errorf("%w: %q", domain.ErrInvalidEmail, raw)
	}

	return emailAddress{email: email, localPart: localPart, domain: strings.ToLower(domainName)}, nil
}
