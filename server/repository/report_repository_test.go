package repository

import (
	"testing"
	"time"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func reportDec(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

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
	})

	t.Run("given events when paginating then count and page match", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		require.NoError(t, db.Create(&models.Event{Name: "A", Open: true}).Error)
		require.NoError(t, db.Create(&models.Event{Name: "B", Open: true}).Error)
		r := NewReportRepository(db)
		count, err := r.CountEventSummaries()
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
		page, err := r.ListEventSummariesPage(0, 1)
		require.NoError(t, err)
		require.Len(t, page, 1)
	})

	t.Run("given orders and outgoings when summing liquid funds then incoming minus outgoing", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Gala", Open: true}
		customer := models.Customer{Name: "Cliente"}
		require.NoError(t, db.Create(&ev).Error)
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&models.Order{
			EventID:     ev.ID,
			CustomerID:  customer.ID,
			OrderAmount: reportDec("80"),
			PaidValue:   reportDec("80"),
		}).Error)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev.ID,
			Description: "rent",
			Amount:      reportDec("20"),
		}).Error)
		r := NewReportRepository(db)
		total, err := r.SumEventSummariesLiquidFunds()
		require.NoError(t, err)
		assert.True(t, total.Equal(reportDec("60")))
	})
}

func TestReportRepository_OutgoingsInDateRangePagination(t *testing.T) {
	t.Run("given outgoings when counting and summing then values match range", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Ev", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		from := time.Date(2025, 1, 5, 0, 0, 0, 0, time.UTC)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev.ID,
			Description: "one",
			Amount:      reportDec("3"),
			CreatedAt:   from.Add(10 * time.Hour),
		}).Error)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev.ID,
			Description: "two",
			Amount:      reportDec("2"),
			CreatedAt:   from.Add(11 * time.Hour),
		}).Error)

		r := NewReportRepository(db)
		toEnd := from.Add(24 * time.Hour)
		count, err := r.CountOutgoingsInDateRange(from, toEnd)
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
		sum, err := r.SumOutgoingAmountInDateRange(from, toEnd)
		require.NoError(t, err)
		assert.True(t, sum.Equal(reportDec("5")))
		page, err := r.FindOutgoingsInDateRangePage(from, toEnd, 0, 1)
		require.NoError(t, err)
		require.Len(t, page, 1)
	})
}

func TestReportRepository_SoldProductsByEvent(t *testing.T) {
	t.Run("given order line when listing sold products then row and revenue aggregate", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Feira", Open: true}
		customer := models.Customer{Name: "João"}
		product := models.Product{Name: "Água", Price: reportDec("2")}
		require.NoError(t, db.Create(&ev).Error)
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&product).Error)
		order := models.Order{
			EventID:     ev.ID,
			CustomerID:  customer.ID,
			OrderAmount: reportDec("10"),
			PaidValue:   reportDec("10"),
		}
		require.NoError(t, db.Create(&order).Error)
		require.NoError(t, db.Create(&models.OrderProduct{
			OrderID:         order.ID,
			CustomerID:      customer.ID,
			ProductID:       product.ID,
			ProductQuantity: 1,
		}).Error)

		r := NewReportRepository(db)
		count, err := r.CountSoldProductsByEvent(ev.ID)
		require.NoError(t, err)
		assert.Equal(t, int64(1), count)
		revenue, err := r.SumSoldProductsRevenueByEvent(ev.ID)
		require.NoError(t, err)
		assert.True(t, revenue.Equal(reportDec("10")))
		rows, err := r.ListSoldProductsByEventPage(ev.ID, 0, 10)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		assert.Equal(t, "Água", rows[0].ProductName)
	})
}
