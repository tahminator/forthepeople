package envconfig

type Google struct {
	ClientID     string
	ClientSecret string
}

func ReadGoogle(env *Reader) Google {
	return Google{
		ClientID:     env.Required("GOOGLE_CLIENT_ID"),
		ClientSecret: env.Required("GOOGLE_CLIENT_SECRET"),
	}
}
