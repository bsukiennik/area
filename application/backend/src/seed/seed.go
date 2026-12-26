package seed

import (
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Seeded administrator for ENG-ADMIN. Idempotent: an existing admin@area.com
// account is left untouched (support can disable it through the admin API).
const (
	AdminEmail    = "admin@area.com"
	AdminPassword = "Area2026!"
)

var statements = []string{
	`INSERT INTO services (name) VALUES ('GitHub') ON CONFLICT (name) DO NOTHING`,
	`INSERT INTO services (name) VALUES ('Discord') ON CONFLICT (name) DO NOTHING`,
	`INSERT INTO actions (name, description, service_id)
		SELECT 'On pull request', 'Triggered when a pull request is opened', id
		FROM services WHERE name = 'GitHub'
		ON CONFLICT (service_id, name) DO NOTHING`,
	`INSERT INTO conditions (name, description, service_id)
		SELECT 'Branch is main', 'True when the pull request targets the main branch', id
		FROM services WHERE name = 'GitHub'
		ON CONFLICT (service_id, name) DO NOTHING`,
	`INSERT INTO reactions (name, description, service_id)
		SELECT 'Add comment', 'Post a comment on the pull request', id
		FROM services WHERE name = 'GitHub'
		ON CONFLICT (service_id, name) DO NOTHING`,
	`INSERT INTO reactions (name, description, service_id)
		SELECT 'Approve pull request', 'Approve the pull request', id
		FROM services WHERE name = 'GitHub'
		ON CONFLICT (service_id, name) DO NOTHING`,
	`INSERT INTO reactions (name, description, service_id)
		SELECT 'Send Discord message', 'Post an AREA message to a Discord channel webhook', id
		FROM services WHERE name = 'Discord'
		ON CONFLICT (service_id, name) DO NOTHING`,
	`INSERT INTO actions (name, description, service_id)
		SELECT 'On message', 'Triggered when a message is sent in an allowed Discord channel', id
		FROM services WHERE name = 'Discord'
		ON CONFLICT (service_id, name) DO NOTHING`,
	`INSERT INTO conditions (name, description, service_id)
		SELECT 'Contains keyword', 'True when a Discord message contains the workflow keyword', id
		FROM services WHERE name = 'Discord'
		ON CONFLICT (service_id, name) DO NOTHING`,
}

func Seed(db *gorm.DB) error {
	// Existing databases created before ENG-ADMIN lack services.active and
	// admin_audit_log; add them idempotently so the seed can run on both fresh
	// and pre-existing volumes without a separate migration tool.
	extras := []string{
		`ALTER TABLE services ADD COLUMN IF NOT EXISTS active BOOLEAN NOT NULL DEFAULT TRUE`,
		`ALTER TABLE services ADD COLUMN IF NOT EXISTS created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE services ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP`,
		`CREATE TABLE IF NOT EXISTS admin_audit_log (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			actor_user_id BIGINT NOT NULL,
			actor_email VARCHAR(255) NOT NULL,
			action VARCHAR(64) NOT NULL,
			target_type VARCHAR(32) NOT NULL,
			target_id BIGINT NOT NULL,
			details TEXT,
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE OR REPLACE FUNCTION prevent_admin_audit_log_mutation()
			RETURNS TRIGGER AS $$
			BEGIN
				RAISE EXCEPTION 'admin_audit_log is append-only';
			END;
			$$ LANGUAGE plpgsql`,
		`DROP TRIGGER IF EXISTS admin_audit_log_append_only ON admin_audit_log`,
		`CREATE TRIGGER admin_audit_log_append_only
			BEFORE UPDATE OR DELETE ON admin_audit_log
			FOR EACH ROW EXECUTE FUNCTION prevent_admin_audit_log_mutation()`,
		`DROP TRIGGER IF EXISTS set_updated_at_services ON services`,
		`CREATE TRIGGER set_updated_at_services
			BEFORE UPDATE ON services
			FOR EACH ROW EXECUTE FUNCTION set_updated_at()`,
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash seeded admin password: %w", err)
	}

	if err := db.Transaction(func(tx *gorm.DB) error {
		for i, statement := range append(extras, statements...) {
			if err := tx.Exec(statement).Error; err != nil {
				return fmt.Errorf("seed statement %d: %w", i+1, err)
			}
		}
		if err := tx.Exec(
			`INSERT INTO users (email, password_hash, active, role) VALUES (?, ?, TRUE, 'admin') ON CONFLICT (email) DO NOTHING`,
			AdminEmail, string(hash),
		).Error; err != nil {
			return fmt.Errorf("seed admin account: %w", err)
		}
		return nil
	}); err != nil {
		return err
	}

	log.Printf("seeded service catalog and administrator (%d statements)", len(extras)+len(statements)+1)
	return nil
}
