package models_test

import (
	"testing"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestCustomerCreditMovements_UnusedBalance(t *testing.T) {
	t.Run("troco grant without use is the whole change", func(t *testing.T) {
		movements := models.CustomerCreditMovements{{
			Amount:    decimal.RequireFromString("-50"),
			Direction: models.CreditDirectionGrant,
		}}
		assert.True(t, movements.UnusedBalance().Equal(decimal.RequireFromString("50")))
	})

	t.Run("use subtracts from grants", func(t *testing.T) {
		movements := models.CustomerCreditMovements{
			{Amount: decimal.RequireFromString("-50"), Direction: models.CreditDirectionGrant},
			{Amount: decimal.RequireFromString("20"), Direction: models.CreditDirectionUse},
		}
		assert.True(t, movements.UnusedBalance().Equal(decimal.RequireFromString("30")))
	})
}
