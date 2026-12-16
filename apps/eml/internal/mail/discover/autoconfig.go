package discover

import (
	"encoding/xml"
	"strings"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
)

type clientConfig struct {
	Providers []emailProvider `xml:"emailProvider"`
}

type emailProvider struct {
	DisplayName string         `xml:"displayName"`
	Incoming    []serverConfig `xml:"incomingServer"`
	Outgoing    []serverConfig `xml:"outgoingServer"`
}

type serverConfig struct {
	Type       string `xml:"type,attr"`
	Hostname   string `xml:"hostname"`
	Port       int    `xml:"port"`
	SocketType string `xml:"socketType"`
	Username   string `xml:"username"`
}

func parseAutoconfig(body []byte, address emailAddress) (domain.MailboxDiscovery, bool) {
	var config clientConfig

	if err := xml.Unmarshal(body, &config); err != nil {
		return domain.MailboxDiscovery{}, false
	}

	for _, provider := range config.Providers {
		incoming, ok := pick(provider.Incoming, "imap")
		if !ok {
			continue
		}

		outgoing, ok := pick(provider.Outgoing, "smtp")
		if !ok {
			continue
		}

		result := domain.MailboxDiscovery{
			Username: expand(incoming.config.Username, address),
			IMAP:     incoming.settings(address),
			SMTP:     outgoing.settings(address),
		}

		if result.Username == "" {
			result.Username = address.email
		}

		if name := strings.TrimSpace(provider.DisplayName); name != "" {
			result.ProviderName = &name
		}

		return result, true
	}

	return domain.MailboxDiscovery{}, false
}

type pickedServer struct {
	config   serverConfig
	security domain.ConnectionSecurity
}

func (p pickedServer) settings(address emailAddress) domain.ServerSettings {
	return domain.ServerSettings{
		Host:     strings.ToLower(expand(p.config.Hostname, address)),
		Port:     p.config.Port,
		Security: p.security,
	}
}

func pick(servers []serverConfig, kind string) (pickedServer, bool) {
	var fallback *pickedServer

	for _, server := range servers {
		if !strings.EqualFold(server.Type, kind) || strings.TrimSpace(server.Hostname) == "" || server.Port <= 0 || server.Port > 65535 {
			continue
		}

		switch strings.ToUpper(strings.TrimSpace(server.SocketType)) {
		case "SSL", "TLS":
			return pickedServer{config: server, security: domain.ConnectionSecurityTLS}, true
		case "STARTTLS":
			if fallback == nil {
				fallback = &pickedServer{config: server, security: domain.ConnectionSecurityStartTLS}
			}
		}
	}

	if fallback == nil {
		return pickedServer{}, false
	}

	return *fallback, true
}

func expand(value string, address emailAddress) string {
	return strings.NewReplacer(
		"%EMAILADDRESS%", address.email,
		"%EMAILLOCALPART%", address.localPart,
		"%EMAILDOMAIN%", address.domain,
	).Replace(strings.TrimSpace(value))
}
