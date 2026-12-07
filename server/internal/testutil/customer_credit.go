package testutil

import (
	"testing"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// SetCustomerCredit sets credit_balance on an existing customer row.
func SetCustomerCredit(t *testing.T, db *gorm.DB, customerID int, balance string) {
	t.Helper()
	amount, err := decimal.NewFromString(balance)
	require.NoError(t, err)
	require.NoError(t, db.Model(&models.Customer{ID: customerID}).Update("credit_balance", amount).Error)
}