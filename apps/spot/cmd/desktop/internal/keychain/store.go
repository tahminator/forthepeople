package keychain

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"

	"github.com/tahminator/forthepeople/internal/secret"
)

const (
	service = "io.tahmid.spot"
	account = "spotify-refresh-token"
)

type Store struct{}

func (Store) Load() (secret.String, error) {
	value, err := keyring.Get(service, account)
	if errors.Is(err, keyring.ErrNotFound) {
		return secret.String{}, nil
	}

	if err != nil {
		return secret.String{}, fmt.Errorf("read the keychain: %w", err)
	}

	return secret.New(value), nil
}

func (Store) Save(refresh secret.String) error {
	if err := keyring.Set(service, account, refresh.Reveal()); err != nil {
		return fmt.Errorf("save to the keychain: %w", err)
	}

	return nil
}

func (Store) Delete() error {
	if err := keyring.Delete(service, account); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("remove from the keychain: %w", err)
	}

	return nil
}
