package service

import (
	"testing"
	"time"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/pagination"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func reportDec(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

func TestReportService_ListEventSummariesPage(t *testing.T) {
	t.Run("given two events when paging then total liquid funds covers all events", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev1 := models.Event{Name: "Alpha", Open: true}
		ev2 := models.Event{Name: "Beta", Open: true}
		require.NoError(t, db.Create(&ev1).Error)
		require.NoError(t, db.Create(&ev2).Error)
		customer := models.Customer{Name: "Cliente"}
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&models.Order{
			EventID:     ev1.ID,
			CustomerID:  customer.ID,
			OrderAmount: reportDec("100"),
			PaidValue:   reportDec("100"),
		}).Error)
		require.NoError(t, db.Create(&models.Order{
			EventID:     ev2.ID,
			CustomerID:  customer.ID,
			OrderAmount: reportDec("50"),
			PaidValue:   reportDec("50"),
		}).Error)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev2.ID,
			Description: "ice",
			Amount:      reportDec("10"),
		}).Error)

		svc := NewReportService(repository.NewReportRepository(db))
		page, err := svc.ListEventSummariesPage(pagination.Params{Page: 1, PageSize: 1, Offset: 0})
		require.NoError(t, err)
		require.Len(t, page.Items, 1)
		assert.Equal(t, int64(2), page.TotalCount)
		assert.True(t, page.TotalLiquidFunds.Equal(reportDec("140")))
	})
}

func TestReportService_OutgoingReportRowsInRangePage(t *testing.T) {
	t.Run("given outgoings in range when paging then total amount is full period", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Party", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		day := time.Date(2025, 6, 10, 12, 0, 0, 0, time.UTC)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev.ID,
			Description: "a",
			Amount:      reportDec("5"),
			CreatedAt:   day,
		}).Error)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev.ID,
			Description: "b",
			Amount:      reportDec("7"),
			CreatedAt:   day.Add(time.Hour),
		}).Error)

		svc := NewReportService(repository.NewReportRepository(db))
		from := time.Date(2025, 6, 10, 0, 0, 0, 0, time.UTC)
		toEnd := from.Add(24 * time.Hour)
		page, err := svc.OutgoingReportRowsInRangePage(from, toEnd, pagination.Params{Page: 1, PageSize: 1, Offset: 0})
		require.NoError(t, err)
		require.Len(t, page.Items, 1)
		assert.Equal(t, int64(2), page.TotalCount)
		assert.True(t, page.TotalAmount.Equal(reportDec("12")))
	})
}

func TestReportService_ListSoldProductsByEventPage(t *testing.T) {
	t.Run("given order lines when paging then total revenue sums order amounts", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Fair", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		customer := models.Customer{Name: "Ana"}
		product := models.Product{Name: "Suco", Price: reportDec("3")}
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&product).Error)
		order := models.Order{
			EventID:     ev.ID,
			CustomerID:  customer.ID,
			OrderAmount: reportDec("30"),
			PaidValue:   reportDec("30"),
		}
		require.NoError(t, db.Create(&order).Error)
		require.NoError(t, db.Create(&models.OrderProduct{
			OrderID:         order.ID,
			CustomerID:      customer.ID,
			ProductID:       product.ID,
			ProductQuantity: 2,
		}).Error)

		svc := NewReportService(repository.NewReportRepository(db))
		page, err := svc.ListSoldProductsByEventPage(ev.ID, pagination.Params{Page: 1, PageSize: 10, Offset: 0})
		require.NoError(t, err)
		require.Len(t, page.Items, 1)
		assert.Equal(t, int64(1), page.TotalCount)
		assert.True(t, page.TotalRevenue.Equal(reportDec("30")))
		assert.Equal(t, "Suco", page.Items[0].ProductName)
	})
}