package oauthserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
	"github.com/tahminator/forthepeople/internal/oauth"
	"github.com/tahminator/forthepeople/internal/telemetry"
	"github.com/tahminator/forthepeople/internal/token"
)

const (
	authorizationRequestTTL = 10 * time.Minute
	authorizationCodeTTL    = 60 * time.Second
	unusedClientRetention   = 7 * 24 * time.Hour
	maxClientNameLength     = 100
	maxRedirectURIs         = 10
	maxStateLength          = 512
)

type ProtectedResource struct {
	URL           string
	Scopes        []oauth.Scope
	DefaultScopes []oauth.Scope
	RequiredScope oauth.Scope
}

type Config struct {
	App             string
	Scopes          oauth.Scopes
	Issuer          string
	ConsentPath     string
	Resources       []ProtectedResource
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	GrantMaxAge     time.Duration
}

type Member struct {
	Email string
	Name  *string
}

type Members interface {
	Member(ctx context.Context, userID uuid.UUID, resource string) (Member, error)
}

type AccessTokenSigner interface {
	Sign(claims accesstoken.Claims) (string, error)
}

type Dependencies struct {
	Fetcher  clientMetadataFetcher
	Signer   AccessTokenSigner
	Members  Members
	Recorder telemetry.Recorder
}

type Repositories struct {
	Clients        ClientStore
	Authorizations AuthorizationStore
	Grants         GrantStore
	Tokens         TokenStore
}

type clientMetadataFetcher interface {
	Fetch(ctx context.Context, clientID string) (FetchedClient, error)
}

type Service struct {
	cfg            Config
	clients        ClientStore
	authorizations AuthorizationStore
	grants         GrantStore
	tokens         TokenStore
	fetcher        clientMetadataFetcher
	signer         AccessTokenSigner
	members        Members
	recorder       telemetry.Recorder
	now            func() time.Time
}

func NewService(cfg Config, repos Repositories, deps Dependencies) *Service {
	return &Service{
		cfg:            cfg,
		clients:        repos.Clients,
		authorizations: repos.Authorizations,
		grants:         repos.Grants,
		tokens:         repos.Tokens,
		fetcher:        deps.Fetcher,
		signer:         deps.Signer,
		members:        deps.Members,
		recorder:       deps.Recorder,
		now:            time.Now,
	}
}

func (s *Service) Config() Config {
	return s.cfg
}

func (s *Service) ResolveClient(ctx context.Context, clientID string) (Client, error) {
	if clientID == "" {
		return Client{}, oauth.NewError(oauth.ErrInvalidClient, "client_id is required")
	}

	if IsMetadataDocumentClientID(clientID) {
		return s.resolveMetadataDocumentClient(ctx, clientID)
	}

	client, err := s.clients.Find(ctx, clientID)
	if errors.Is(err, errs.ErrNotFound) {
		return Client{}, oauth.NewError(oauth.ErrInvalidClient, "unknown client_id")
	}

	if err != nil {
		return Client{}, err
	}

	return client, nil
}

func (s *Service) resolveMetadataDocumentClient(ctx context.Context, clientID string) (Client, error) {
	cached, err := s.clients.Find(ctx, clientID)
	if err != nil && !errors.Is(err, errs.ErrNotFound) {
		return Client{}, err
	}

	if err == nil && cached.MetadataExpiresAt != nil && cached.MetadataExpiresAt.After(s.now()) {
		return cached, nil
	}

	fetched, err := s.fetcher.Fetch(ctx, clientID)
	if err != nil {
		s.recorder.OAuthClientRegistered(telemetry.ClientSourceMetadataDocument, telemetry.OAuthOutcomeInvalidClient)

		return Client{}, err
	}

	client := fetched.Client
	expiresAt := s.now().Add(fetched.MaxAge)
	client.MetadataExpiresAt = &expiresAt

	if err := s.clients.Upsert(ctx, client); err != nil {
		return Client{}, err
	}

	s.recorder.OAuthClientRegistered(telemetry.ClientSourceMetadataDocument, telemetry.OAuthOutcomeSuccess)

	return client, nil
}

type RegistrationRequest struct {
	ClientName              string
	ClientURI               string
	LogoURI                 string
	RedirectURIs            []string
	GrantTypes              []string
	ResponseTypes           []string
	TokenEndpointAuthMethod string
}

type RegisteredClient struct {
	Client       Client
	ClientSecret string
}

func (s *Service) Register(ctx context.Context, request RegistrationRequest) (RegisteredClient, error) {
	registered, err := s.register(ctx, request)

	outcome := telemetry.OAuthOutcomeSuccess
	if err != nil {
		outcome = oauthOutcomeOf(err)
	}

	s.recorder.OAuthClientRegistered(telemetry.ClientSourceRegistered, outcome)

	return registered, err
}

func (s *Service) register(ctx context.Context, request RegistrationRequest) (RegisteredClient, error) {
	if len(request.RedirectURIs) == 0 || len(request.RedirectURIs) > maxRedirectURIs {
		return RegisteredClient{}, oauth.NewError(oauth.ErrInvalidRedirectURI, fmt.Sprintf("between 1 and %d redirect_uris are required", maxRedirectURIs))
	}

	for _, redirectURI := range request.RedirectURIs {
		if err := oauth.ValidateRedirectURI(redirectURI); err != nil {
			return RegisteredClient{}, oauth.NewError(oauth.ErrInvalidRedirectURI, err.Error())
		}
	}

	for _, grantType := range request.GrantTypes {
		if grantType != "authorization_code" && grantType != "refresh_token" {
			return RegisteredClient{}, oauth.NewError(oauth.ErrInvalidClientMetadata, fmt.Sprintf("unsupported grant_type %q", grantType))
		}
	}

	for _, responseType := range request.ResponseTypes {
		if responseType != "code" {
			return RegisteredClient{}, oauth.NewError(oauth.ErrInvalidClientMetadata, fmt.Sprintf("unsupported response_type %q", responseType))
		}
	}

	method := TokenAuthMethod(request.TokenEndpointAuthMethod)
	if method == "" {
		method = TokenAuthNone
	}

	if !method.Valid() {
		return RegisteredClient{}, oauth.NewError(oauth.ErrInvalidClientMetadata, fmt.Sprintf("unsupported token_endpoint_auth_method %q", method))
	}

	name := strings.TrimSpace(request.ClientName)
	if name == "" {
		name = "Unnamed app"
	}

	if len([]rune(name)) > maxClientNameLength {
		name = string([]rune(name)[:maxClientNameLength])
	}

	client := Client{
		ID:                      s.cfg.App + "_client_" + token.Random(),
		Source:                  ClientSourceRegistered,
		ClientName:              name,
		ClientURI:               httpsOrNil(request.ClientURI),
		RedirectURIs:            request.RedirectURIs,
		TokenEndpointAuthMethod: method,
		CreatedAt:               s.now(),
	}

	var secret string

	if method != TokenAuthNone {
		secret = s.cfg.App + "_cs_" + token.Random()
		client.ClientSecretHash = token.Hash(secret)
	}

	if err := s.clients.DeleteUnusedRegistered(ctx, s.now().Add(-unusedClientRetention)); err != nil {
		slog.WarnContext(ctx, "delete unused oauth clients", "err", err)
	}

	if err := s.clients.Create(ctx, client); err != nil {
		return RegisteredClient{}, err
	}

	return RegisteredClient{Client: client, ClientSecret: secret}, nil
}

type AuthorizeRequest struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	CodeChallenge       string
	CodeChallengeMethod string
	State               string
	Scope               string
	Resource            string
}

type AuthorizeResult struct {
	RequestToken string
	RedirectURI  string
}

func (s *Service) Authorize(ctx context.Context, request AuthorizeRequest) (AuthorizeResult, error) {
	client, err := s.ResolveClient(ctx, request.ClientID)
	if err != nil {
		return AuthorizeResult{}, err
	}

	redirectURI := request.RedirectURI
	if redirectURI == "" && len(client.RedirectURIs) == 1 {
		redirectURI = client.RedirectURIs[0]
	}

	if redirectURI == "" || !oauth.MatchRedirectURI(client.RedirectURIs, redirectURI) {
		return AuthorizeResult{}, oauth.NewError(oauth.ErrInvalidRequest, "redirect_uri is not registered for this client")
	}

	fail := func(code oauth.ErrorCode, description string) (AuthorizeResult, error) {
		return AuthorizeResult{RedirectURI: redirectURI}, oauth.NewRedirectableError(code, description)
	}

	if request.ResponseType != "code" {
		return fail(oauth.ErrUnsupportedResponseType, "response_type must be code")
	}

	if request.CodeChallengeMethod != "S256" || !oauth.ValidChallenge(request.CodeChallenge) {
		return fail(oauth.ErrInvalidRequest, "a PKCE code_challenge with code_challenge_method S256 is required")
	}

	if len(request.State) > maxStateLength {
		return fail(oauth.ErrInvalidRequest, "state is too long")
	}

	scopes, err := s.cfg.Scopes.Parse(request.Scope)
	if err != nil {
		return fail(oauth.ErrInvalidScope, err.Error())
	}

	resource, ok := s.targetOf(normalizeResource(request.Resource), scopes)
	if !ok {
		return fail(oauth.ErrInvalidTarget, "resource must be one of "+s.resourceURLs())
	}

	if len(scopes) == 0 {
		scopes = slices.Clone(resource.DefaultScopes)
	}

	if !oauth.Subset(scopes, resource.Scopes) {
		return fail(oauth.ErrInvalidScope, "only "+s.cfg.Scopes.Format(resource.Scopes)+" may be requested for "+resource.URL)
	}

	if !slices.Contains(scopes, resource.RequiredScope) {
		scopes = append([]oauth.Scope{resource.RequiredScope}, scopes...)
	}

	requestToken := token.Random()

	var state *string
	if request.State != "" {
		state = &request.State
	}

	err = s.authorizations.Create(ctx, NewAuthorization{
		RequestTokenHash: token.Hash(requestToken),
		ClientID:         client.ID,
		RedirectURI:      redirectURI,
		Scope:            s.cfg.Scopes.Format(scopes),
		Resource:         resource.URL,
		State:            state,
		CodeChallenge:    request.CodeChallenge,
		ExpiresAt:        s.now().Add(authorizationRequestTTL),
	})
	if err != nil {
		return AuthorizeResult{RedirectURI: redirectURI}, err
	}

	return AuthorizeResult{RequestToken: requestToken, RedirectURI: redirectURI}, nil
}

type PendingConsent struct {
	Client      Client
	RedirectURI string
	Resource    string
	Scopes      []oauth.Scope
	ExpiresAt   time.Time
}

func (s *Service) PendingRequest(ctx context.Context, requestToken string) (PendingConsent, error) {
	authorization, err := s.authorizations.FindPending(ctx, token.Hash(requestToken))
	if err != nil {
		return PendingConsent{}, err
	}

	client, err := s.clients.Find(ctx, authorization.ClientID)
	if err != nil {
		return PendingConsent{}, err
	}

	scopes, err := s.cfg.Scopes.Parse(authorization.Scope)
	if err != nil {
		return PendingConsent{}, err
	}

	return PendingConsent{
		Client:      client,
		RedirectURI: authorization.RedirectURI,
		Resource:    authorization.Resource,
		Scopes:      scopes,
		ExpiresAt:   authorization.ExpiresAt,
	}, nil
}

func (s *Service) Approve(ctx context.Context, userID uuid.UUID, requestToken string, approved []oauth.Scope) (string, error) {
	authorization, err := s.authorizations.FindPending(ctx, token.Hash(requestToken))
	if err != nil {
		return "", err
	}

	catalog := s.cfg.Scopes

	requested, err := catalog.Parse(authorization.Scope)
	if err != nil {
		return "", err
	}

	approved, err = catalog.Parse(catalog.Format(approved))
	if err != nil {
		return "", err
	}

	resource, ok := s.resource(authorization.Resource)
	if !ok {
		return "", fmt.Errorf("%w: %s is no longer served", errs.ErrConflict, authorization.Resource)
	}

	if !slices.Contains(approved, resource.RequiredScope) || !oauth.Subset(approved, requested) {
		return "", fmt.Errorf("%w: approve %s and only scopes the app asked for", errs.ErrConflict, resource.RequiredScope)
	}

	if _, err := s.members.Member(ctx, userID, resource.URL); err != nil {
		return "", err
	}

	scope := catalog.Format(approved)

	grantID, err := s.grants.Upsert(ctx, userID, authorization.ClientID, scope, authorization.Resource, s.now().Add(s.cfg.GrantMaxAge))
	if err != nil {
		return "", err
	}

	code := token.Random()

	err = s.authorizations.Approve(ctx, AuthorizationApproval{
		ID:            authorization.ID,
		UserID:        userID,
		Scope:         scope,
		GrantID:       grantID,
		CodeHash:      token.Hash(code),
		CodeExpiresAt: s.now().Add(authorizationCodeTTL),
	})
	if err != nil {
		return "", err
	}

	s.recorder.OAuthConsentDecided(telemetry.ConsentApproved)

	return s.redirectWith(authorization, url.Values{"code": {code}}), nil
}

func (s *Service) Deny(ctx context.Context, requestToken string) (string, error) {
	authorization, err := s.authorizations.FindPending(ctx, token.Hash(requestToken))
	if err != nil {
		return "", err
	}

	if err := s.authorizations.DeletePending(ctx, authorization.ID); err != nil {
		return "", err
	}

	s.recorder.OAuthConsentDecided(telemetry.ConsentDenied)

	return s.redirectWith(authorization, url.Values{
		"error":             {string(oauth.ErrAccessDenied)},
		"error_description": {"the user denied access"},
	}), nil
}

func (s *Service) RedirectError(redirectURI, state string, err *oauth.Error) string {
	values := url.Values{"error": {string(err.Code)}, "error_description": {err.Description}}

	if state != "" {
		values.Set("state", state)
	}

	values.Set("iss", s.cfg.Issuer)

	return appendQuery(redirectURI, values)
}

func (s *Service) redirectWith(authorization Authorization, values url.Values) string {
	if authorization.State != nil {
		values.Set("state", *authorization.State)
	}

	values.Set("iss", s.cfg.Issuer)

	return appendQuery(authorization.RedirectURI, values)
}

func (s *Service) ListGrants(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Grant, int, error) {
	return s.grants.ListByUser(ctx, userID, limit, offset)
}

func (s *Service) RevokeGrant(ctx context.Context, userID, grantID uuid.UUID) error {
	return s.grants.Delete(ctx, userID, grantID)
}

func (s *Service) RevokeResources(ctx context.Context, userID uuid.UUID, resources []string) error {
	return s.grants.DeleteByUserResources(ctx, userID, resources)
}

func appendQuery(rawURL string, values url.Values) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}

	query := parsed.Query()

	for key, list := range values {
		for _, value := range list {
			query.Add(key, value)
		}
	}

	parsed.RawQuery = query.Encode()

	return parsed.String()
}

func (s *Service) targetOf(requested string, scopes []oauth.Scope) (ProtectedResource, bool) {
	if requested != "" {
		return s.resource(requested)
	}

	if len(scopes) == 0 {
		return ProtectedResource{}, false
	}

	for _, resource := range s.cfg.Resources {
		if oauth.Subset(scopes, resource.Scopes) {
			return resource, true
		}
	}

	return ProtectedResource{}, false
}

func (s *Service) resourceURLs() string {
	urls := make([]string, 0, len(s.cfg.Resources))

	for _, resource := range s.cfg.Resources {
		urls = append(urls, resource.URL)
	}

	return strings.Join(urls, ", ")
}

func (s *Service) resource(url string) (ProtectedResource, bool) {
	for _, resource := range s.cfg.Resources {
		if resource.URL == url {
			return resource, true
		}
	}

	return ProtectedResource{}, false
}

func normalizeResource(resource string) string {
	return strings.TrimSuffix(resource, "/")
}

func httpsOrNil(raw string) *string {
	parsed, err := url.Parse(raw)
	if raw == "" || err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return nil
	}

	return &raw
}

func oauthOutcomeOf(err error) telemetry.OAuthOutcome {
	oauthErr, ok := oauth.AsError(err)
	if !ok {
		return telemetry.OAuthOutcomeError
	}

	if outcome, ok := oauthOutcomes[oauthErr.Code]; ok {
		return outcome
	}

	return telemetry.OAuthOutcomeInvalidRequest
}

var oauthOutcomes = map[oauth.ErrorCode]telemetry.OAuthOutcome{
	oauth.ErrInvalidClient: telemetry.OAuthOutcomeInvalidClient,
	oauth.ErrInvalidGrant:  telemetry.OAuthOutcomeInvalidGrant,
	oauth.ErrServerError:   telemetry.OAuthOutcomeError,
}
