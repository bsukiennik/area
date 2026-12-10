package migrations

import (
	"gorm.io/gorm"
)

// statements mirrors application/database/init/001_init.sql so the backend can
// create the same tables even when the init script did not run. The users table
// (and the set_updated_at trigger) still come from that script; the foreign
// keys below depend on it.
var statements = []string{
	`INSERT INTO services (name) VALUES ('GitHub') ON CONFLICT (name) DO NOTHING`,
}

// Migrate creates the tables on startup and seeds the GitHub service row.
func Migrate(db *gorm.DB) error {
	for _, statement := range statements {
		if err := db.Exec(statement).Error; err != nil {
			return err
		}
	}
	return nil
}
