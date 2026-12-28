package envconfig

import "errors"

func ReadSecretKey(env *Reader) []byte {
	key := env.Required("SECRET_KEY")
	if key != "" && len(key) != 32 {
		env.Fail(errors.New("SECRET_KEY must be exactly 32 characters"))
	}

	return []byte(key)
}
