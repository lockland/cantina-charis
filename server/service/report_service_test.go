package service

import (
	"testing"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReportService_ListEventSummariesWithBalances(t *testing.T) {
	t.Run("given troco as credit when summarizing then liquid funds stay sales minus expenses", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		event := models.Event{
			Name:       "Almoço",
			Open:       true,
			OpenAmount: decimal.RequireFromString("100"),
		}
		require.NoError(t, db.Create(&event).Error)
		customer := models.Customer{Name: "Ana"}
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&models.CustomerCreditMovement{
			CustomerID: customer.ID,
			EventID:    event.ID,
			Amount:     decimal.RequireFromString("-50"),
			Direction:  models.CreditDirectionGrant,
		}).Error)
		require.NoError(t, db.Create(&models.Order{
			CustomerID:  customer.ID,
			EventID:     event.ID,
			OrderAmount: decimal.RequireFromString("20"),
			PaidValue:   decimal.Zero,
		}).Error)
		require.NoError(t, db.Create(&models.Outgoing{
			Description: "Gás",
			Amount:      decimal.RequireFromString("5"),
			EventID:     event.ID,
		}).Error)

		rows, err := NewReportService(repository.NewReportRepository(db)).ListEventSummariesWithBalances()
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.True(t, rows[0].CreditsReceived.Equal(decimal.RequireFromString("50")))
		assert.True(t, rows[0].Incoming.Equal(decimal.RequireFromString("20")))
		assert.True(t, rows[0].LiquidFunds.Equal(decimal.RequireFromString("15")))
		assert.True(t, rows[0].Balance.Equal(decimal.RequireFromString("115")))
	})
}
