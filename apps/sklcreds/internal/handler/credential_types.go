package handler

import (
	"time"

	"github.com/tahminator/forthepeople/apps/sklcreds/internal/domain"
	"github.com/tahminator/forthepeople/internal/secret"
)

type Authenticator struct {
	Algorithm domain.TOTPAlgorithm `json:"algorithm" enum:"SHA1,SHA256,SHA512"`
	Digits    int                  `json:"digits" enum:"6,8"`
	Period    int                  `json:"period" minimum:"1" maximum:"300" doc:"Seconds each code lasts"`
}

type SavedCredentials struct {
	Email            string        `json:"email"`
	PasswordSet      bool          `json:"passwordSet" doc:"The password is saved; it is never returned here"`
	AuthenticatorSet bool          `json:"authenticatorSet" doc:"The authenticator key is saved; it is never returned"`
	Authenticator    Authenticator `json:"authenticator"`
	UpdatedAt        time.Time     `json:"updatedAt"`
}

type CredentialStatus struct {
	Credentials *SavedCredentials `json:"credentials,omitempty" doc:"Missing until a school login is saved"`
}

type SaveCredentialsBody struct {
	Email         string        `json:"email" minLength:"1" maxLength:"320" doc:"School email address"`
	Password      secret.String `json:"password" doc:"School password"`
	Authenticator secret.String `json:"authenticator" doc:"Authenticator setup key in base32, or the otpauth://totp/ link from its QR code"`
}

type TOTP struct {
	Code        string `json:"code" doc:"Current authenticator code"`
	RemainingMs int64  `json:"remainingMs" doc:"Milliseconds until the code expires"`
}

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password" doc:"School password, in plain text"`
	TOTP     TOTP   `json:"totp"`
}

type CredentialStatusOutput struct {
	Body CredentialStatus
}

type SaveCredentialsInput struct {
	Body SaveCredentialsBody
}

type SavedCredentialsOutput struct {
	Body SavedCredentials
}

type LoginOutput struct {
	Body Login
}

func toSavedCredentials(credentials domain.Credentials) SavedCredentials {
	settings := credentials.TOTP()

	return SavedCredentials{
		Email:            credentials.Email,
		PasswordSet:      true,
		AuthenticatorSet: true,
		Authenticator: Authenticator{
			Algorithm: settings.Algorithm,
			Digits:    settings.Digits,
			Period:    int(settings.Period / time.Second),
		},
		UpdatedAt: credentials.UpdatedAt,
	}
}

func toLogin(login domain.Login) Login {
	return Login{
		Email:    login.Email,
		Password: login.Password.Reveal(),
		TOTP: TOTP{
			Code:        login.TOTP.Code,
			RemainingMs: login.TOTP.Remaining.Milliseconds(),
		},
	}
}
