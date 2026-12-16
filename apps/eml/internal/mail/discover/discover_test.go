package discover

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type fakeResolver struct {
	mx  map[string][]*net.MX
	srv map[string][]*net.SRV
}

func (r fakeResolver) LookupMX(_ context.Context, name string) ([]*net.MX, error) {
	records, ok := r.mx[name]
	if !ok {
		return nil, errors.New("no such host")
	}

	return records, nil
}

func (r fakeResolver) LookupSRV(_ context.Context, service, proto, name string) (string, []*net.SRV, error) {
	records, ok := r.srv["_"+service+"._"+proto+"."+name]
	if !ok {
		return "", nil, errors.New("no such host")
	}

	return "", records, nil
}

type fakeFetcher map[string]string

func (f fakeFetcher) Fetch(_ context.Context, url string) ([]byte, error) {
	body, ok := f[url]
	if !ok {
		return nil, errors.New("HTTP 404")
	}

	return []byte(body), nil
}

const fastmailConfig = `<?xml version="1.0"?>
<clientConfig version="1.1">
  <emailProvider id="fastmail.com">
    <displayName>Fastmail</displayName>
    <incomingServer type="pop3">
      <hostname>pop.fastmail.com</hostname>
      <port>995</port>
      <socketType>SSL</socketType>
      <username>%EMAILADDRESS%</username>
    </incomingServer>
    <incomingServer type="imap">
      <hostname>imap.fastmail.com</hostname>
      <port>143</port>
      <socketType>STARTTLS</socketType>
      <username>%EMAILADDRESS%</username>
    </incomingServer>
    <incomingServer type="imap">
      <hostname>imap.fastmail.com</hostname>
      <port>993</port>
      <socketType>SSL</socketType>
      <username>%EMAILADDRESS%</username>
    </incomingServer>
    <outgoingServer type="smtp">
      <hostname>smtp.fastmail.com</hostname>
      <port>25</port>
      <socketType>plain</socketType>
    </outgoingServer>
    <outgoingServer type="smtp">
      <hostname>smtp.fastmail.com</hostname>
      <port>587</port>
      <socketType>STARTTLS</socketType>
    </outgoingServer>
  </emailProvider>
</clientConfig>`

const localPartConfig = `<clientConfig version="1.1">
  <emailProvider id="example.org">
    <incomingServer type="imap">
      <hostname>mail.%EMAILDOMAIN%</hostname>
      <port>993</port>
      <socketType>SSL</socketType>
      <username>%EMAILLOCALPART%</username>
    </incomingServer>
    <outgoingServer type="smtp">
      <hostname>mail.%EMAILDOMAIN%</hostname>
      <port>465</port>
      <socketType>SSL</socketType>
    </outgoingServer>
  </emailProvider>
</clientConfig>`

const gmailConfig = `<clientConfig version="1.1">
  <emailProvider id="googlemail.com">
    <domain>nyu.edu</domain>
    <displayName>Google Mail</displayName>
    <incomingServer type="imap">
      <hostname>imap.gmail.com</hostname>
      <port>993</port>
      <socketType>SSL</socketType>
      <username>%EMAILADDRESS%</username>
    </incomingServer>
    <outgoingServer type="smtp">
      <hostname>smtp.gmail.com</hostname>
      <port>465</port>
      <socketType>SSL</socketType>
      <username>%EMAILADDRESS%</username>
    </outgoingServer>
  </emailProvider>
</clientConfig>`

const plainOnlyConfig = `<clientConfig version="1.1">
  <emailProvider id="plain.example">
    <incomingServer type="imap">
      <hostname>imap.plain.example</hostname>
      <port>143</port>
      <socketType>plain</socketType>
    </incomingServer>
    <outgoingServer type="smtp">
      <hostname>smtp.plain.example</hostname>
      <port>25</port>
      <socketType>plain</socketType>
    </outgoingServer>
  </emailProvider>
</clientConfig>`

func TestDiscover(t *testing.T) {
	tls := domain.ConnectionSecurityTLS
	startTLS := domain.ConnectionSecurityStartTLS

	tests := []struct {
		name     string
		email    string
		resolver fakeResolver
		fetcher  fakeFetcher
		want     domain.MailboxDiscovery
	}{
		{
			name:  "gmail address",
			email: "Someone@gmail.com",
			resolver: fakeResolver{mx: map[string][]*net.MX{
				"gmail.com": {{Host: "gmail-smtp-in.l.google.com."}},
			}},
			want: domain.MailboxDiscovery{Google: true, Username: "Someone@gmail.com", Source: domain.DiscoverySourceMX},
		},
		{
			name:  "workspace on a custom domain",
			email: "me@company.example",
			resolver: fakeResolver{mx: map[string][]*net.MX{
				"company.example": {{Host: "smtp.google.com."}},
			}},
			want: domain.MailboxDiscovery{Google: true, Username: "me@company.example", Source: domain.DiscoverySourceMX},
		},
		{
			name:  "workspace behind a mail filter found through ispdb",
			email: "me@school.example",
			resolver: fakeResolver{mx: map[string][]*net.MX{
				"school.example": {{Host: "mxa-00256a01.gslb.pphosted.com."}},
			}},
			fetcher: fakeFetcher{"https://autoconfig.thunderbird.net/v1.1/school.example": gmailConfig},
			want:    domain.MailboxDiscovery{Google: true, Username: "me@school.example", Source: domain.DiscoverySourceISPDB},
		},
		{
			name:  "domain autoconfig prefers implicit tls",
			email: "me@fastmail.example",
			fetcher: fakeFetcher{
				"https://autoconfig.fastmail.example/mail/config-v1.1.xml?emailaddress=me%40fastmail.example": fastmailConfig,
			},
			want: domain.MailboxDiscovery{
				ProviderName: new("Fastmail"),
				Username:     "me@fastmail.example",
				IMAP:         domain.ServerSettings{Host: "imap.fastmail.com", Port: 993, Security: tls},
				SMTP:         domain.ServerSettings{Host: "smtp.fastmail.com", Port: 587, Security: startTLS},
				Source:       domain.DiscoverySourceAutoconfig,
			},
		},
		{
			name:  "well-known autoconfig with placeholders",
			email: "me@example.org",
			fetcher: fakeFetcher{
				"https://example.org/.well-known/autoconfig/mail/config-v1.1.xml": localPartConfig,
			},
			want: domain.MailboxDiscovery{
				Username: "me",
				IMAP:     domain.ServerSettings{Host: "mail.example.org", Port: 993, Security: tls},
				SMTP:     domain.ServerSettings{Host: "mail.example.org", Port: 465, Security: tls},
				Source:   domain.DiscoverySourceAutoconfig,
			},
		},
		{
			name:  "thunderbird ispdb",
			email: "me@fastmail.com",
			resolver: fakeResolver{mx: map[string][]*net.MX{
				"fastmail.com": {{Host: "in1-smtp.messagingengine.com."}},
			}},
			fetcher: fakeFetcher{"https://autoconfig.thunderbird.net/v1.1/fastmail.com": fastmailConfig},
			want: domain.MailboxDiscovery{
				ProviderName: new("Fastmail"),
				Username:     "me@fastmail.com",
				IMAP:         domain.ServerSettings{Host: "imap.fastmail.com", Port: 993, Security: tls},
				SMTP:         domain.ServerSettings{Host: "smtp.fastmail.com", Port: 587, Security: startTLS},
				Source:       domain.DiscoverySourceISPDB,
			},
		},
		{
			name:  "srv records",
			email: "me@srv.example",
			resolver: fakeResolver{srv: map[string][]*net.SRV{
				"_imaps._tcp.srv.example":       {{Target: "imap.host.example.", Port: 993}},
				"_submissions._tcp.srv.example": {{Target: ".", Port: 0}},
				"_submission._tcp.srv.example":  {{Target: "smtp.host.example.", Port: 587}},
			}},
			want: domain.MailboxDiscovery{
				Username: "me@srv.example",
				IMAP:     domain.ServerSettings{Host: "imap.host.example", Port: 993, Security: tls},
				SMTP:     domain.ServerSettings{Host: "smtp.host.example", Port: 587, Security: startTLS},
				Source:   domain.DiscoverySourceSRV,
			},
		},
		{
			name:    "plain-text only config falls back to a guess",
			email:   "me@plain.example",
			fetcher: fakeFetcher{"https://autoconfig.thunderbird.net/v1.1/plain.example": plainOnlyConfig},
			want: domain.MailboxDiscovery{
				Username: "me@plain.example",
				IMAP:     domain.ServerSettings{Host: "imap.plain.example", Port: 993, Security: tls},
				SMTP:     domain.ServerSettings{Host: "smtp.plain.example", Port: 465, Security: tls},
				Source:   domain.DiscoverySourceGuess,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := New(test.resolver, test.fetcher).Discover(context.Background(), test.email)
			if err != nil {
				t.Fatalf("Discover: %v", err)
			}

			if !equalResult(got, test.want) {
				t.Fatalf("Discover = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestDiscoverRejectsInvalidEmail(t *testing.T) {
	for _, email := range []string{"", "me", "me@", "@example.com", "me@localhost", "me@exa mple.com", "me@host:8080.com"} {
		t.Run(email, func(t *testing.T) {
			_, err := New(fakeResolver{}, fakeFetcher{}).Discover(context.Background(), email)
			if !errors.Is(err, domain.ErrInvalidEmail) {
				t.Fatalf("Discover(%q) error = %v, want ErrInvalidEmail", email, err)
			}
		})
	}
}

func equalResult(a, b domain.MailboxDiscovery) bool {
	if (a.ProviderName == nil) != (b.ProviderName == nil) {
		return false
	}

	if a.ProviderName != nil && *a.ProviderName != *b.ProviderName {
		return false
	}

	a.ProviderName, b.ProviderName = nil, nil

	return a == b
}
