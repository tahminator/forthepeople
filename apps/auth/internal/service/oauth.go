package service

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"uuid"

	"github.com/tahminator/forthepeople/apps/auth/internal/domain"
	"github.com/tahminator/forthepeople/apps/auth/internal/oauthserver"
	"github.com/tahminator/forthepeople/apps/auth/internal/repository"
	"github.com/tahminator/forthepeople/internal/accesstoken"
	"github.com/tahminator/forthepeople/internal/errs"
)

type OAuthMembers struct {
	members repository.MemberRepository
	clients domain.Clients
}

func NewOAuthMembers(members repository.MemberRepository, clients domain.Clients) OAuthMembers {
	return OAuthMembers{members: members, clients: clients}
}

func (m OAuthMembers) Member(ctx context.Context, userID uuid.UUID, resource string) (oauthserver.Member, error) {
	client, ok := m.clients.ByResource(resource)
	if !ok {
		return oauthserver.Member{}, fmt.Errorf("%w: %s is not an app's resource", errs.ErrNotAllowed, resource)
	}

	member, err := m.members.Find(ctx, userID)
	if errors.Is(err, errs.ErrNotFound) {
		return oauthserver.Member{}, fmt.Errorf("%w: this person was removed", errs.ErrNotAllowed)
	}

	if err != nil {
		return oauthserver.Member{}, err
	}

	if _, ok := member.AccessTo(client.ID); !ok {
		return oauthserver.Member{}, fmt.Errorf("%w: %s has no access to %s", errs.ErrNotAllowed, member.Email, client.ID)
	}

	return oauthserver.Member{Email: member.Email, Name: member.Name}, nil
}

type TokenSigner struct {
	key   ed25519.PrivateKey
	keyID string
}

func NewTokenSigner(key ed25519.PrivateKey) TokenSigner {
	public, _ := key.Public().(ed25519.PublicKey)

	return TokenSigner{key: key, keyID: domain.SigningKeyID(public)}
}

func (s TokenSigner) Sign(claims accesstoken.Claims) (string, error) {
	return accesstoken.Sign(s.key, s.keyID, claims)
}

func OAuthResources(clients domain.Clients) []oauthserver.ProtectedResource {
	resources := clients.Resources()
	protected := make([]oauthserver.ProtectedResource, 0, len(resources))

	for _, resource := range resources {
		protected = append(protected, oauthserver.ProtectedResource{
			URL:           resource.URL,
			Scopes:        resource.Scopes,
			DefaultScopes: resource.Scopes,
			RequiredScope: resource.Required,
		})
	}

	return protected
}
