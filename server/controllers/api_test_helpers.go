package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/middleware"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/lockland/cantina-charis/server/service"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type creditAPITestOptions struct {
	ProductionAuth bool
}

func newCreditAPITestApp(db *gorm.DB, opts creditAPITestOptions) *fiber.App {
	orderRepo := repository.NewOrderRepository(db)
	eventRepo := repository.NewEventRepository(db)
	creditRepo := repository.NewCreditRepository(db)
	debitRepo := repository.NewDebitRepository(db)
	productRepo := repository.NewProductRepository(db)
	customerRepo := repository.NewCustomerRepository(db)
	creditSvc := service.NewCreditService(creditRepo)

	orderCtrl := NewOrderController(service.NewOrderService(orderRepo, eventRepo, creditSvc))
	creditCtrl := NewCreditController(creditSvc)
	debitCtrl := NewDebitController(service.NewDebitService(debitRepo), creditSvc)
	eventCtrl := NewEventController(service.NewEventService(eventRepo))
	productCtrl := NewProductController(service.NewProductService(productRepo))
	customerCtrl := NewCustomerController(service.NewCustomerService(customerRepo))

	app := fiber.New()
	if opts.ProductionAuth {
		app.Use(middleware.Auth())
		app.Use(middleware.Authorize())
	} else {
		app.Use(func(c fiber.Ctx) error {
			c.Locals("role", "admin")
			c.Locals("username", "admin")
			return c.Next()
		})
	}

	api := app.Group("/api")
	api.Get("/auth/me", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"role":     c.Locals("role"),
			"username": c.Locals("username"),
		})
	})
	api.Post("/events", eventCtrl.CreateEvent)
	api.Get("/events", eventCtrl.GetEvents)
	api.Post("/products", productCtrl.CreateProduct)
	api.Get("/products/enabled", productCtrl.GetEnabledProducts)
	api.Post("/orders", orderCtrl.CreateOrder)
	api.Get("/credits/balance", creditCtrl.GetBalance)
	api.Post("/credits/:customer_id/use", creditCtrl.UseCredit)
	api.Post("/credits/:customer_id/zero", creditCtrl.ZeroCredit)
	api.Get("/debits", debitCtrl.GetDebits)
	api.Put("/debits/:customer_id/pay", debitCtrl.PayDebits)
	api.Get("/customers", customerCtrl.GetCustomers)
	return app
}

func adminTestPassword() string {
	return os.Getenv("ADMIN_PASSWORD")
}

func apiTestPost(t *testing.T, app *fiber.App, path, payload string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodPost, path, strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	req.SetBasicAuth("admin", adminTestPassword())
	resp, err := app.Test(req)
	require.NoError(t, err)
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func apiTestPut(t *testing.T, app *fiber.App, path, payload string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodPut, path, strings.NewReader(payload))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	req.SetBasicAuth("admin", adminTestPassword())
	resp, err := app.Test(req)
	require.NoError(t, err)
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func apiTestGet(t *testing.T, app *fiber.App, path string) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(fiber.MethodGet, path, nil)
	req.SetBasicAuth("admin", adminTestPassword())
	resp, err := app.Test(req)
	require.NoError(t, err)
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func assertJSONDecimalField(t *testing.T, body []byte, field, want string) {
	t.Helper()
	var row map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &row))
	assertJSONRawDecimal(t, row[field], want)
}

func assertJSONRawDecimal(t *testing.T, raw json.RawMessage, want string) {
	t.Helper()
	got, err := parseJSONDecimal(raw)
	require.NoError(t, err)
	expected := decimal.RequireFromString(want)
	assert.True(t, got.Equal(expected), "want %s got %s", want, got.String())
}

func parseJSONDecimal(raw json.RawMessage) (decimal.Decimal, error) {
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		return decimal.NewFromString(asString)
	}
	var asNumber float64
	if err := json.Unmarshal(raw, &asNumber); err == nil {
		return decimal.NewFromFloat(asNumber), nil
	}
	return decimal.Zero, fmt.Errorf("not a decimal json value: %s", string(raw))
}