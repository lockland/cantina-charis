package testutil

import (
	"path/filepath"
	"testing"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openSQLiteAt(t *testing.T, path string, cfg gorm.Config) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(path), &cfg)
	require.NoError(t, err)
	require.NoError(t, db.Exec("PRAGMA foreign_keys = ON;").Error)
	require.NoError(t, db.AutoMigrate(
		&models.Event{},
		&models.Outgoing{},
		&models.Customer{},
		&models.Product{},
		&models.Order{},
		&models.OrderProduct{},
	))
	if !db.Migrator().HasColumn(&models.Customer{}, "CreditBalance") {
		require.NoError(t, db.Migrator().AddColumn(&models.Customer{}, "CreditBalance"))
	}
	return db
}

// OpenSQLite returns a migrated GORM handle on a temporary SQLite file (tests only).
func OpenSQLite(t *testing.T) *gorm.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	return openSQLiteAt(t, path, gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
}

// OpenSQLiteProductionLike uses the same GORM flags as database.Connect (FullSaveAssociations).
// Regression: Save(order) must not cascade Customer or troco-as-credit is wiped (see saveOrderRowTx).
func OpenSQLiteProductionLike(t *testing.T) *gorm.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "production-like.db")
	return openSQLiteAt(t, path, gorm.Config{
		Logger:               logger.Default.LogMode(logger.Silent),
		FullSaveAssociations: true,
	})
}
