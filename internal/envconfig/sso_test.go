package envconfig

import "testing"

func TestReadSSO(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		appEnv  Environment
		wantURL string
		wantErr bool
	}{
		{name: "defaults to production auth", appEnv: Production, wantURL: DefaultSSOURL},
		{name: "a local auth in development", env: map[string]string{"SSO_URL": "http://localhost:5176", "SSO_DEV_IDENTITY": "true"}, appEnv: Development, wantURL: "http://localhost:5176"},
		{name: "plain http in production", env: map[string]string{"SSO_URL": "http://auth.tahmid.io"}, appEnv: Production, wantErr: true},
		{name: "a path", env: map[string]string{"SSO_URL": "https://auth.tahmid.io/x"}, appEnv: Production, wantErr: true},
		{name: "dev identity in production", env: map[string]string{"SSO_DEV_IDENTITY": "true"}, appEnv: Production, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, key := range []string{"SSO_URL", "SSO_INTERNAL_URL", "SSO_IDENTITY_TOKEN_FILE", "SSO_DEV_IDENTITY"} {
				t.Setenv(key, tt.env[key])
			}

			env := &Reader{}
			cfg := ReadSSO(env, tt.appEnv)

			if (env.Err() != nil) != tt.wantErr {
				t.Fatalf("Err = %v, want error %t", env.Err(), tt.wantErr)
			}

			if !tt.wantErr && cfg.URL != tt.wantURL {
				t.Errorf("URL = %q, want %q", cfg.URL, tt.wantURL)
			}
		})
	}
}
