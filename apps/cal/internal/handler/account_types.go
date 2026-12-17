package handler

import (
	"time"
	"uuid"

	"github.com/tahminator/forthepeople/apps/cal/internal/domain"
)

type Account struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	DisplayName  *string    `json:"displayName" doc:"Name shown in cal instead of the address"`
	Color        string     `json:"color" enum:"blue,gray,indigo,teal,pink"`
	Position     int        `json:"position"`
	Status       string     `json:"status" enum:"active,needs_reauth,error"`
	HostedDomain *string    `json:"hostedDomain" doc:"Google Workspace domain, null for personal Gmail"`
	IsDefault    bool       `json:"isDefault"`
	Notify       bool       `json:"notify"`
	LastSyncedAt *time.Time `json:"lastSyncedAt"`
	LastError    *string    `json:"lastError"`
	CreatedAt    time.Time  `json:"createdAt"`
}

func newAccount(account domain.Account) Account {
	return Account{
		ID:           account.ID,
		Email:        account.Email,
		DisplayName:  account.DisplayName,
		Color:        string(account.Color),
		Position:     account.Position,
		Status:       string(account.Status),
		HostedDomain: account.GoogleHostedDomain,
		IsDefault:    account.IsDefault,
		Notify:       account.Notify,
		LastSyncedAt: account.LastSyncedAt,
		LastError:    account.LastError,
		CreatedAt:    account.CreatedAt,
	}
}

type AccountList struct {
	Items []Account `json:"items" nullable:"false"`
	Limit int       `json:"limit" doc:"How many accounts a user can connect at once"`
}

type AccountListOutput struct {
	Body AccountList
}

type AccountOutput struct {
	Body Account
}

type AccountPathInput struct {
	AccountID string `path:"accountId" format:"uuid"`
}

type UpdateAccountBody struct {
	DisplayName *string `json:"displayName,omitempty" maxLength:"80" required:"false" doc:"Empty clears it"`
	Color       *string `json:"color,omitempty" enum:"blue,gray,indigo,teal,pink" required:"false"`
	Position    *int    `json:"position,omitempty" minimum:"0" maximum:"1000" required:"false"`
	Notify      *bool   `json:"notify,omitempty" required:"false"`
	IsDefault   *bool   `json:"isDefault,omitempty" required:"false" doc:"true makes this the default account; false is ignored"`
}

type UpdateAccountInput struct {
	AccountPathInput
	Body UpdateAccountBody
}
