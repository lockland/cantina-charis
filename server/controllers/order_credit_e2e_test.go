package controllers

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderCreditE2E(t *testing.T) {
	t.Run("given overpay with troco as credit when posting order then customer credit_balance in response is troco", func(t *testing.T) {
		db := testutil.OpenSQLiteProductionLike(t)
		ev := models.Event{Name: "event", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "Agua", Price: decimal.RequireFromString("4")}
		require.NoError(t, db.Create(&product).Error)
		customer := models.Customer{Name: "Douglas/Gabi"}
		require.NoError(t, db.Create(&customer).Error)

		app := newCreditAPITestApp(db, creditAPITestOptions{})
		payload := fmt.Sprintf(`{
			"event_id": %d,
			"customer_name": "Douglas/Gabi",
			"customer_paid_value": 100,
			"order_amount": 4,
			"leave_change_as_credit": true,
			"take_away": false,
			"observation": "",
			"products": [{"id": %d, "name": "Agua", "quantity": 1, "price": 4, "total": 4}]
		}`, ev.ID, product.ID)

		status, body := apiTestPost(t, app, "/api/orders", payload)
		require.Equal(t, fiber.StatusOK, status, string(body))
		assertJSONDecimalField(t, body, "paid_value", "4")

		var response struct {
			Customer struct {
				CreditBalance json.RawMessage `json:"credit_balance"`
			} `json:"customer"`
		}
		require.NoError(t, json.Unmarshal(body, &response))
		assertJSONRawDecimal(t, response.Customer.CreditBalance, "96")
	})

	t.Run("given troco as credit via api then use credit quits half of next open order", func(t *testing.T) {
		db := testutil.OpenSQLiteProductionLike(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "Prato", Price: decimal.RequireFromString("1")}
		require.NoError(t, db.Create(&product).Error)

		app := newCreditAPITestApp(db, creditAPITestOptions{})

		firstPayload := fmt.Sprintf(`{
			"event_id": %d,
			"customer_name": "Douglas",
			"customer_paid_value": 100,
			"order_amount": 40,
			"leave_change_as_credit": true,
			"take_away": false,
			"observation": "",
			"products": [{"id": %d, "name": "Prato", "quantity": 1, "price": 1, "total": 1}]
		}`, ev.ID, product.ID)

		status, firstBody := apiTestPost(t, app, "/api/orders", firstPayload)
		require.Equal(t, fiber.StatusOK, status, string(firstBody))

		var firstOrder struct {
			CustomerID int `json:"customer_id"`
		}
		require.NoError(t, json.Unmarshal(firstBody, &firstOrder))
		require.NotZero(t, firstOrder.CustomerID)

		status, balanceBody := apiTestGet(t, app, "/api/credits/balance?customer_name=Douglas")
		require.Equal(t, fiber.StatusOK, status, string(balanceBody))
		assertJSONDecimalField(t, balanceBody, "unused_credit", "60")

		secondPayload := fmt.Sprintf(`{
			"event_id": %d,
			"customer_name": "Douglas",
			"customer_paid_value": 0,
			"order_amount": 80,
			"leave_change_as_credit": false,
			"products": [{"id": %d, "name": "Prato", "quantity": 1, "price": 1, "total": 1}]
		}`, ev.ID, product.ID)

		status, secondBody := apiTestPost(t, app, "/api/orders", secondPayload)
		require.Equal(t, fiber.StatusOK, status, string(secondBody))
		assertJSONDecimalField(t, secondBody, "paid_value", "60")

		status, balanceBody = apiTestGet(t, app, "/api/credits/balance?customer_name=Douglas")
		require.Equal(t, fiber.StatusOK, status, string(balanceBody))
		assertJSONDecimalField(t, balanceBody, "unused_credit", "0")

		status, debitsBody := apiTestGet(t, app, "/api/debits")
		require.Equal(t, fiber.StatusOK, status, string(debitsBody))

		var debits []struct {
			Customer struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			} `json:"customer"`
			Total  json.RawMessage `json:"total"`
			Credit json.RawMessage `json:"credit"`
			Orders []struct {
				PaidValue   json.RawMessage `json:"paid_value"`
				OrderAmount json.RawMessage `json:"order_amount"`
			} `json:"orders"`
		}
		require.NoError(t, json.Unmarshal(debitsBody, &debits))
		require.Len(t, debits, 1)
		assert.Equal(t, "Douglas", debits[0].Customer.Name)
		assertJSONRawDecimal(t, debits[0].Total, "20")
		assertJSONRawDecimal(t, debits[0].Credit, "0")
		require.Len(t, debits[0].Orders, 1)
		assertJSONRawDecimal(t, debits[0].Orders[0].PaidValue, "60")
		assertJSONRawDecimal(t, debits[0].Orders[0].OrderAmount, "80")
	})

	t.Run("given prior open debt when new order is paid then credit is not consumed", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "Prato", Price: decimal.RequireFromString("1")}
		require.NoError(t, db.Create(&product).Error)
		customer := models.Customer{Name: "Paulo"}
		require.NoError(t, db.Create(&customer).Error)
		testutil.SetCustomerCredit(t, db, customer.ID, "80")
		require.NoError(t, db.Create(&models.Order{
			CustomerID:  customer.ID,
			EventID:     ev.ID,
			OrderAmount: decimal.RequireFromString("30"),
			PaidValue:   decimal.RequireFromString("0"),
		}).Error)

		app := newCreditAPITestApp(db, creditAPITestOptions{})
		payload := fmt.Sprintf(`{
			"event_id": %d,
			"customer_name": "Paulo",
			"customer_paid_value": 50,
			"order_amount": 50,
			"products": [{"id": %d, "name": "Prato", "quantity": 1, "price": 1, "total": 1}]
		}`, ev.ID, product.ID)

		status, body := apiTestPost(t, app, "/api/orders", payload)
		require.Equal(t, fiber.StatusOK, status, string(body))
		assertJSONDecimalField(t, body, "paid_value", "50")

		status, balanceBody := apiTestGet(t, app, "/api/credits/balance?customer_name=Paulo")
		require.Equal(t, fiber.StatusOK, status, string(balanceBody))
		assertJSONDecimalField(t, balanceBody, "unused_credit", "80")

		status, debitsBody := apiTestGet(t, app, "/api/debits")
		require.Equal(t, fiber.StatusOK, status, string(debitsBody))
		var debits []struct {
			Total json.RawMessage `json:"total"`
		}
		require.NoError(t, json.Unmarshal(debitsBody, &debits))
		require.Len(t, debits, 1)
		assertJSONRawDecimal(t, debits[0].Total, "30")
	})

	t.Run("given prior open debt when new order is unpaid then credit pays only the new order", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "Prato", Price: decimal.RequireFromString("1")}
		require.NoError(t, db.Create(&product).Error)
		customer := models.Customer{Name: "Rita"}
		require.NoError(t, db.Create(&customer).Error)
		testutil.SetCustomerCredit(t, db, customer.ID, "50")
		require.NoError(t, db.Create(&models.Order{
			CustomerID:  customer.ID,
			EventID:     ev.ID,
			OrderAmount: decimal.RequireFromString("20"),
			PaidValue:   decimal.RequireFromString("5"),
		}).Error)

		app := newCreditAPITestApp(db, creditAPITestOptions{})
		payload := fmt.Sprintf(`{
			"event_id": %d,
			"customer_name": "Rita",
			"customer_paid_value": 0,
			"order_amount": 40,
			"products": [{"id": %d, "name": "Prato", "quantity": 1, "price": 1, "total": 1}]
		}`, ev.ID, product.ID)

		status, body := apiTestPost(t, app, "/api/orders", payload)
		require.Equal(t, fiber.StatusOK, status, string(body))
		assertJSONDecimalField(t, body, "paid_value", "40")

		status, debitsBody := apiTestGet(t, app, "/api/debits")
		require.Equal(t, fiber.StatusOK, status, string(debitsBody))
		var debits []struct {
			Total json.RawMessage `json:"total"`
		}
		require.NoError(t, json.Unmarshal(debitsBody, &debits))
		require.Len(t, debits, 1)
		assertJSONRawDecimal(t, debits[0].Total, "15")
	})

	t.Run("given customer with credit and no open orders when listing debits then customer appears with credit only", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "Prato", Price: decimal.RequireFromString("40")}
		require.NoError(t, db.Create(&product).Error)

		app := newCreditAPITestApp(db, creditAPITestOptions{})

		firstPayload := fmt.Sprintf(`{
			"event_id": %d,
			"customer_name": "Só crédito",
			"customer_paid_value": 100,
			"order_amount": 40,
			"leave_change_as_credit": true,
			"products": [{"id": %d, "name": "Prato", "quantity": 1, "price": 40, "total": 40}]
		}`, ev.ID, product.ID)

		status, firstBody := apiTestPost(t, app, "/api/orders", firstPayload)
		require.Equal(t, fiber.StatusOK, status, string(firstBody))

		status, debitsBody := apiTestGet(t, app, "/api/debits")
		require.Equal(t, fiber.StatusOK, status, string(debitsBody))

		var debits []struct {
			Customer struct {
				ID   int    `json:"id"`
				Name string `json:"name"`
			} `json:"customer"`
			Total  json.RawMessage `json:"total"`
			Credit json.RawMessage `json:"credit"`
			Orders []any           `json:"orders"`
		}
		require.NoError(t, json.Unmarshal(debitsBody, &debits))
		require.Len(t, debits, 1)
		assert.Equal(t, "Só crédito", debits[0].Customer.Name)
		assertJSONRawDecimal(t, debits[0].Total, "0")
		assertJSONRawDecimal(t, debits[0].Credit, "60")
		assert.Empty(t, debits[0].Orders)

		status, zeroBody := apiTestPost(t, app, fmt.Sprintf("/api/credits/%d/zero", debits[0].Customer.ID), "{}")
		require.Equal(t, fiber.StatusOK, status, string(zeroBody))

		status, debitsBody = apiTestGet(t, app, "/api/debits")
		require.Equal(t, fiber.StatusOK, status, string(debitsBody))
		require.NoError(t, json.Unmarshal(debitsBody, &debits))
		assert.Empty(t, debits)
	})
}