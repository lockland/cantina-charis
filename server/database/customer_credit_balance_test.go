package database

import (
	"path/filepath"
	"testing"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestEnsureCustomerCreditBalanceColumn_adds_column_on_legacy_table(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`
		CREATE TABLE customers (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			created_at DATETIME,
			updated_at DATETIME
		)
	`).Error)
	require.False(t, db.Migrator().HasColumn(&models.Customer{}, "CreditBalance"))

	ensureCustomerCreditBalanceColumn(db)

	require.True(t, db.Migrator().HasColumn(&models.Customer{}, "CreditBalance"))
}

func TestEnsureCustomerCreditBalanceColumn_normalizes_null_balances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "null-credit.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Customer{}))
	require.NoError(t, db.Create(&models.Customer{Name: "Nula"}).Error)
	require.NoError(t, db.Exec("UPDATE customers SET credit_balance = NULL").Error)

	ensureCustomerCreditBalanceColumn(db)

	var balance float64
	require.NoError(t, db.Raw("SELECT CAST(credit_balance AS REAL) FROM customers LIMIT 1").Scan(&balance).Error)
	require.Equal(t, float64(0), balance)
}