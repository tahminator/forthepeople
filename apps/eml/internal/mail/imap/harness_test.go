package imap

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"

	"github.com/tahminator/forthepeople/apps/eml/internal/domain"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail"
	"github.com/tahminator/forthepeople/apps/eml/internal/mail/mime"
	"github.com/tahminator/forthepeople/apps/eml/internal/secret"
)

const (
	testUser     = "user@example.com"
	testPassword = "hunter2"
)

type literal struct {
	*strings.Reader
}

func (l literal) Size() int64 {
	return int64(l.Len())
}

func newLiteral(content string) imapv2.LiteralReader {
	return literal{strings.NewReader(content)}
}

type sentMail struct {
	from       string
	recipients []string
	data       string
}

type smtpBackend struct {
	mutex sync.Mutex
	sent  []sentMail
}

func (b *smtpBackend) NewSession(*smtp.Conn) (smtp.Session, error) {
	return &smtpSessionStub{backend: b}, nil
}

func (b *smtpBackend) messages() []sentMail {
	b.mutex.Lock()
	defer b.mutex.Unlock()

	return append([]sentMail(nil), b.sent...)
}

type smtpSessionStub struct {
	backend *smtpBackend
	current sentMail
}

func (s *smtpSessionStub) AuthMechanisms() []string {
	return []string{sasl.Plain}
}

func (s *smtpSessionStub) Auth(string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(_, username, password string) error {
		if username != testUser || password != testPassword {
			return smtp.ErrAuthFailed
		}

		return nil
	}), nil
}

func (s *smtpSessionStub) Reset() {
	s.current = sentMail{}
}

func (s *smtpSessionStub) Logout() error {
	return nil
}

func (s *smtpSessionStub) Mail(from string, _ *smtp.MailOptions) error {
	s.current.from = from

	return nil
}

func (s *smtpSessionStub) Rcpt(to string, _ *smtp.RcptOptions) error {
	s.current.recipients = append(s.current.recipients, to)

	return nil
}

func (s *smtpSessionStub) Data(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	s.current.data = string(data)

	s.backend.mutex.Lock()
	s.backend.sent = append(s.backend.sent, s.current)
	s.backend.mutex.Unlock()

	return nil
}

type harness struct {
	provider *Provider
	account  mail.Account
	user     *imapmemserver.User
	smtp     *smtpBackend
}

func newHarness(t *testing.T) *harness {
	t.Helper()

	certificate, pool := testCertificate(t)
	serverTLS := &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12}

	memory := imapmemserver.New()
	user := imapmemserver.NewUser(testUser, testPassword)
	memory.AddUser(user)

	for _, name := range []string{"INBOX", "Sent", "Drafts", "Archive", "Trash"} {
		if err := user.Create(name, nil); err != nil {
			t.Fatal(err)
		}
	}

	imapServer := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return memory.NewSession(), nil, nil
		},
		Caps:         imapv2.CapSet{imapv2.CapIMAP4rev1: {}, imapv2.CapUIDPlus: {}, imapv2.CapMove: {}},
		InsecureAuth: true,
	})

	imapListener := listen(t, serverTLS)

	go func() { _ = imapServer.Serve(imapListener) }()

	t.Cleanup(func() { _ = imapServer.Close() })

	backend := &smtpBackend{}
	smtpServer := smtp.NewServer(backend)
	smtpServer.AllowInsecureAuth = true
	smtpServer.Domain = "localhost"

	smtpListener := listen(t, serverTLS)

	go func() { _ = smtpServer.Serve(smtpListener) }()

	t.Cleanup(func() { _ = smtpServer.Close() })

	provider := &Provider{
		dialer:  mail.NewDialer(mail.AnyAddress, 5*time.Second),
		timeout: 5 * time.Second,
		tls:     &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		build:   fakeBuild,
	}

	account := mail.Account{
		Email:    testUser,
		Username: testUser,
		Password: secret.New(testPassword),
		IMAP:     domain.ServerSettings{Host: "127.0.0.1", Port: port(imapListener), Security: domain.ConnectionSecurityTLS},
		SMTP:     domain.ServerSettings{Host: "127.0.0.1", Port: port(smtpListener), Security: domain.ConnectionSecurityTLS},
	}

	return &harness{provider: provider, account: account, user: user, smtp: backend}
}

func fakeBuild(message mail.Outgoing, options mime.Options) ([]byte, error) {
	var builder strings.Builder

	builder.WriteString("Message-ID: <" + options.MessageID + ">\r\n")
	builder.WriteString("Subject: " + message.Subject + "\r\n")

	if options.BccHeader {
		for _, address := range message.Bcc {
			builder.WriteString("Bcc: " + address.Email + "\r\n")
		}
	}

	builder.WriteString("\r\n" + message.Text + "\r\n")

	return []byte(builder.String()), nil
}

func listen(t *testing.T, config *tls.Config) net.Listener {
	t.Helper()

	listener, err := tls.Listen("tcp", "127.0.0.1:0", config)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	return listener
}

func port(listener net.Listener) int {
	_, value, _ := net.SplitHostPort(listener.Addr().String())
	number, _ := strconv.Atoi(value)

	return number
}

func testCertificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
	}

	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	pool := x509.NewCertPool()
	pool.AddCert(parsed)

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

func (h *harness) add(t *testing.T, folder, content string, when time.Time, flags ...imapv2.Flag) {
	t.Helper()

	if _, err := h.user.Append(folder, newLiteral(content), &imapv2.AppendOptions{Flags: flags, Time: when}); err != nil {
		t.Fatal(err)
	}
}

func plainMessage(id, subject, body string) string {
	return "Message-ID: <" + id + ">\r\nFrom: Alice <alice@example.org>\r\nTo: " + testUser + "\r\nSubject: " + subject +
		"\r\nDate: Mon, 02 Jan 2026 10:00:00 +0000\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n" + body + "\r\n"
}

type recordingSink struct {
	folders  []mail.RemoteFolder
	messages []mail.RemoteMessage
	flags    []mail.FlagChange
}

func (s *recordingSink) Folders(_ context.Context, folders []mail.RemoteFolder) error {
	s.folders = folders

	return nil
}

func (s *recordingSink) Messages(_ context.Context, messages []mail.RemoteMessage) error {
	s.messages = append(s.messages, messages...)

	return nil
}

func (s *recordingSink) Flags(_ context.Context, changes []mail.FlagChange) error {
	s.flags = append(s.flags, changes...)

	return nil
}

func (s *recordingSink) Deleted(context.Context, []string) error {
	return nil
}

func (h *harness) folderMessages(t *testing.T, folder string) []string {
	t.Helper()

	s, err := h.provider.connect(context.Background(), h.account)
	if err != nil {
		t.Fatal(err)
	}

	defer s.close()

	if _, err := s.selectFolder(folder, true); err != nil {
		t.Fatal(err)
	}

	data, err := s.client.UIDSearch(&imapv2.SearchCriteria{}, nil).Wait()
	if err != nil {
		t.Fatal(err)
	}

	var contents []string

	for _, uid := range data.AllUIDs() {
		raw, err := s.fetchFull(folder, uid)
		if err != nil {
			t.Fatal(err)
		}

		contents = append(contents, string(raw))
	}

	return contents
}
