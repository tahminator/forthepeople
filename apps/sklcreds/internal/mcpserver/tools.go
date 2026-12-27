package mcpserver

import "context"

type EmptyInput struct{}

type TOTPOutput struct {
	Code        string `json:"code" jsonschema:"Current authenticator code"`
	RemainingMs int64  `json:"remainingMs" jsonschema:"Milliseconds until the code expires"`
}

type GetCredentialsOutput struct {
	Email    string     `json:"email" jsonschema:"School email address"`
	Password string     `json:"password" jsonschema:"School password, in plain text"`
	TOTP     TOTPOutput `json:"totp"`
}

func (t *toolset) getCredentials(ctx context.Context, _ EmptyInput) (GetCredentialsOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	login, err := t.deps.Credentials.Login(ctx, t.grant.User.ID)
	if err != nil {
		return GetCredentialsOutput{}, err
	}

	return GetCredentialsOutput{
		Email:    login.Email,
		Password: login.Password.Reveal(),
		TOTP: TOTPOutput{
			Code:        login.TOTP.Code,
			RemainingMs: login.TOTP.Remaining.Milliseconds(),
		},
	}, nil
}
