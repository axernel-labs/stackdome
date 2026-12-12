package migrations

import (
	"fmt"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

func addWorkloadTypeColumns() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202607032010",
		Migrate: func(tx *gorm.DB) error {
			if err := tx.Exec("ALTER TABLE stack_resources ADD COLUMN workload_type text NOT NULL DEFAULT 'Service'").Error; err != nil {
				return fmt.Errorf("add workload_type column: %w", err)
			}
			if err := tx.Exec("ALTER TABLE stack_resources ADD COLUMN schedule text").Error; err != nil {
				return fmt.Errorf("add schedule column: %w", err)
			}
			if err := tx.Exec("ALTER TABLE stack_resources ADD COLUMN replicas integer").Error; err != nil {
				return fmt.Errorf("add replicas column: %w", err)
			}

			// The new column defaults to Service. Only legacy stateful rows need a backfill.
			if tx.Migrator().HasColumn("stack_resources", "state_ful") {
				if err := tx.Exec("UPDATE stack_resources SET workload_type = 'StatefulService' WHERE state_ful = TRUE").Error; err != nil {
					return fmt.Errorf("preserve stateful workloads: %w", err)
				}
				if err := tx.Exec("ALTER TABLE stack_resources DROP COLUMN state_ful").Error; err != nil {
					return fmt.Errorf("drop state_ful column: %w", err)
				}
			}
			return nil
		},
	}
}
