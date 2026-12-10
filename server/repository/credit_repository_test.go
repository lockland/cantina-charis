package repository

import (
	"testing"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func creditRepoDec(s string) decimal.Decimal {
	return decimal.RequireFromString(s)
}

func TestCreditRepository_AddCreditBalanceTx_increments_existing_balance(t *testing.T) {
	db := testutil.OpenSQLite(t)
	customer := models.Customer{Name: "Ana"}
	require.NoError(t, db.Create(&customer).Error)
	repo := NewCreditRepository(db)

	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return repo.AddCreditBalanceTx(tx, customer.ID, creditRepoDec("60"))
	}))

	balance, err := repo.UnusedBalance(customer.ID)
	require.NoError(t, err)
	assert.True(t, balance.Equal(creditRepoDec("60")))
}

func TestCreditRepository_AddCreditBalanceTx_when_balance_column_is_null(t *testing.T) {
	db := testutil.OpenSQLite(t)
	customer := models.Customer{Name: "Bia"}
	require.NoError(t, db.Create(&customer).Error)
	require.NoError(t, db.Exec("UPDATE customers SET credit_balance = NULL WHERE id = ?", customer.ID).Error)

	repo := NewCreditRepository(db)
	require.NoError(t, db.Transaction(func(tx *gorm.DB) error {
		return repo.AddCreditBalanceTx(tx, customer.ID, creditRepoDec("25"))
	}))

	balance, err := repo.UnusedBalance(customer.ID)
	require.NoError(t, err)
	assert.True(t, balance.Equal(creditRepoDec("25")))
}