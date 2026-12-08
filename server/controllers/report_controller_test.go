package controllers

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/lockland/cantina-charis/server/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReportController_GetSummaries(t *testing.T) {
	t.Run("given events when get summaries then response is paginated with total liquid funds", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Show", Open: true}
		customer := models.Customer{Name: "Visitante"}
		require.NoError(t, db.Create(&ev).Error)
		require.NoError(t, db.Create(&customer).Error)
		require.NoError(t, db.Create(&models.Order{
			EventID:     ev.ID,
			CustomerID:  customer.ID,
			OrderAmount: decimal.RequireFromString("25"),
			PaidValue:   decimal.RequireFromString("25"),
		}).Error)

		ctrl := NewReportController(service.NewReportService(repository.NewReportRepository(db)))
		app := fiber.New()
		app.Get("/reports/summaries", ctrl.GetSummaries)

		req := httptest.NewRequest(fiber.MethodGet, "/reports/summaries?page=1&page_size=10", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, _ := io.ReadAll(resp.Body)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(body, &payload))
		assert.Equal(t, float64(1), payload["total_count"])
		items, ok := payload["items"].([]any)
		require.True(t, ok)
		assert.Len(t, items, 1)
		assert.NotNil(t, payload["total_liquid_funds"])
	})
}

func TestReportController_GetOutgoingsByDateRange(t *testing.T) {
	t.Run("given missing dates when get outgoings then bad request", func(t *testing.T) {
		ctrl := NewReportController(service.NewReportService(repository.NewReportRepository(testutil.OpenSQLite(t))))
		app := fiber.New()
		app.Get("/reports/outgoings", ctrl.GetOutgoingsByDateRange)

		req := httptest.NewRequest(fiber.MethodGet, "/reports/outgoings", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})

	t.Run("given outgoings in range when get then paginated payload includes total amount", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Ev", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		day := time.Date(2025, 3, 1, 15, 0, 0, 0, time.UTC)
		require.NoError(t, db.Create(&models.Outgoing{
			EventID:     ev.ID,
			Description: "supplies",
			Amount:      decimal.RequireFromString("4"),
			CreatedAt:   day,
		}).Error)

		ctrl := NewReportController(service.NewReportService(repository.NewReportRepository(db)))
		app := fiber.New()
		app.Get("/reports/outgoings", ctrl.GetOutgoingsByDateRange)

		req := httptest.NewRequest(fiber.MethodGet, "/reports/outgoings?from=2025-03-01&to=2025-03-01&page=1&page_size=10", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode)

		body, _ := io.ReadAll(resp.Body)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(body, &payload))
		assert.Equal(t, float64(1), payload["total_count"])
		assert.NotNil(t, payload["total_amount"])
	})
}

func TestReportController_GetSoldProductsByEvent(t *testing.T) {
	t.Run("given invalid event id when get sold products then bad request", func(t *testing.T) {
		ctrl := NewReportController(service.NewReportService(repository.NewReportRepository(testutil.OpenSQLite(t))))
		app := fiber.New()
		app.Get("/reports/sold-products/:event_id", ctrl.GetSoldProductsByEvent)

		req := httptest.NewRequest(fiber.MethodGet, "/reports/sold-products/0", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	})
}