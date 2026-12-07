package repository

import (
	"testing"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReportRepository_ListEventSummaries(t *testing.T) {
	t.Run("given empty db when listing then empty slice", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		r := NewReportRepository(db)
		got, err := r.ListEventSummaries()
		require.NoError(t, err)
		assert.Empty(t, got)
	})

	t.Run("given event when listing then summary includes name", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		require.NoError(t, db.Create(&models.Event{Name: "Gala", Open: true}).Error)
		r := NewReportRepository(db)
		got, err := r.ListEventSummaries()
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "Gala", got[0].Name)
		assert.True(t, got[0].CreditsReceived.Equal(decimal.Zero))
	})

	t.Run("given troco as credit when listing then credits received is that change", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		event := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&event).Error)
		customer := models.Customer{Name: "Ana"}
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&models.CustomerCreditMovement{
			CustomerID: customer.ID,
			EventID:    event.ID,
			Amount:     decimal.RequireFromString("-50"),
			Direction:  models.CreditDirectionGrant,
		}).Error)
		r := NewReportRepository(db)
		got, err := r.ListEventSummaries()
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.True(t, got[0].CreditsReceived.Equal(decimal.RequireFromString("50")))
	})
}
