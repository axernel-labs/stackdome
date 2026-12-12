package migrations

import (
	"github.com/axernel-labs/stackdome/pkg/models"
	"github.com/glebarez/sqlite"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("Workload type migration", func() {
	openStackResourcesTable := func(ddl string) *gorm.DB {
		database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		Expect(err).NotTo(HaveOccurred())
		sqlDB, err := database.DB()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(sqlDB.Close)
		Expect(database.Exec(ddl).Error).NotTo(HaveOccurred())
		return database
	}

	legacyTable := `
		CREATE TABLE stack_resources (
			id TEXT PRIMARY KEY,
			state_ful BOOLEAN
		)
	`

	workloadTypeFor := func(database *gorm.DB, id string) models.WorkloadType {
		var workloadType string
		Expect(database.Raw(`SELECT workload_type FROM stack_resources WHERE id = ?`, id).Scan(&workloadType).Error).NotTo(HaveOccurred())
		return models.WorkloadType(workloadType)
	}

	It("preserves stateful workloads and keeps false and NULL rows as Service", func() {
		database := openStackResourcesTable(legacyTable)
		Expect(database.Exec(`
			INSERT INTO stack_resources (id, state_ful) VALUES
				('stateful', TRUE),
				('service', FALSE),
				('unset', NULL)
		`).Error).NotTo(HaveOccurred())

		Expect(addWorkloadTypeColumns().Migrate(database)).To(Succeed())

		Expect(workloadTypeFor(database, "stateful")).To(Equal(models.WorkloadTypeStatefulService))
		Expect(workloadTypeFor(database, "service")).To(Equal(models.WorkloadTypeService))
		Expect(workloadTypeFor(database, "unset")).To(Equal(models.WorkloadTypeService))
	})

	It("drops the legacy state_ful column", func() {
		database := openStackResourcesTable(legacyTable)

		Expect(addWorkloadTypeColumns().Migrate(database)).To(Succeed())

		Expect(database.Migrator().HasColumn("stack_resources", "state_ful")).To(BeFalse())
	})

	It("defaults new rows to Service", func() {
		database := openStackResourcesTable(legacyTable)

		Expect(addWorkloadTypeColumns().Migrate(database)).To(Succeed())

		Expect(database.Exec(`INSERT INTO stack_resources (id) VALUES ('future')`).Error).NotTo(HaveOccurred())
		Expect(workloadTypeFor(database, "future")).To(Equal(models.WorkloadTypeService))
	})

	It("migrates tables without a legacy state_ful column", func() {
		database := openStackResourcesTable(`
			CREATE TABLE stack_resources (
				id TEXT PRIMARY KEY
			)
		`)

		Expect(addWorkloadTypeColumns().Migrate(database)).To(Succeed())

		Expect(database.Exec(`INSERT INTO stack_resources (id) VALUES ('future')`).Error).NotTo(HaveOccurred())
		Expect(workloadTypeFor(database, "future")).To(Equal(models.WorkloadTypeService))
	})
})
