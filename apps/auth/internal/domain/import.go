package domain

type ImportedUser struct {
	App       string  `db:"app"`
	Email     string  `db:"email"`
	GoogleSub *string `db:"google_sub"`
	Name      *string `db:"name"`
	IsAdmin   bool    `db:"is_admin"`
}
