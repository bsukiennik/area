package seed

import (
	"fmt"
	"log"

	"gorm.io/gorm"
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
	if err := db.Transaction(func(tx *gorm.DB) error {
		for i, statement := range statements {
			if err := tx.Exec(statement).Error; err != nil {
				return fmt.Errorf("seed statement %d: %w", i+1, err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	log.Printf("seeded service catalog (%d statements)", len(statements))
	return nil
}
