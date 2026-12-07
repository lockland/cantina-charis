package controllers

import (
	"encoding/json"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// openSQLiteLegacyCustomers simula bancos antigos sem customers.credit_balance.
func openSQLiteLegacyCustomers(t *testing.T) *gorm.DB {
	t.Helper()
	db := testutil.OpenSQLite(t)
	require.True(t, db.Migrator().HasColumn(&models.Customer{}, "CreditBalance"))
	require.NoError(t, db.Migrator().DropColumn(&models.Customer{}, "CreditBalance"))
	require.False(t, db.Migrator().HasColumn(&models.Customer{}, "CreditBalance"))
	return db
}

func TestGetDebits_lists_open_orders_when_credit_balance_column_is_missing(t *testing.T) {
	db := openSQLiteLegacyCustomers(t)
	ev := models.Event{Name: "Almoço", Open: true}
	require.NoError(t, db.Create(&ev).Error)
	customer := models.Customer{Name: "Maria"}
	require.NoError(t, db.Omit("CreditBalance").Create(&customer).Error)

	order := models.Order{
		CustomerID:  customer.ID,
		EventID:     ev.ID,
		OrderAmount: decimal.RequireFromString("50"),
		PaidValue:   decimal.RequireFromString("10"),
	}
	require.NoError(t, db.Create(&order).Error)

	app := newCreditAPITestApp(db, creditAPITestOptions{})
	status, body := apiTestGet(t, app, "/api/debits")
	require.Equal(t, fiber.StatusOK, status, string(body))

	var debits []struct {
		Customer struct {
			Name string `json:"name"`
		} `json:"customer"`
		Total  json.RawMessage `json:"total"`
		Credit json.RawMessage `json:"credit"`
		Orders []struct {
			OrderID int `json:"order_id"`
		} `json:"orders"`
	}
	require.NoError(t, json.Unmarshal(body, &debits))
	require.Len(t, debits, 1)
	assert.Equal(t, "Maria", debits[0].Customer.Name)
	assertJSONRawDecimal(t, debits[0].Total, "40")
	assertJSONRawDecimal(t, debits[0].Credit, "0")
	require.Len(t, debits[0].Orders, 1)
	assert.Equal(t, order.ID, debits[0].Orders[0].OrderID)
}

func TestGetDebits_returns_credit_when_customer_has_open_orders_and_balance(t *testing.T) {
	db := testutil.OpenSQLite(t)
	ev := models.Event{Name: "Almoço", Open: true}
	require.NoError(t, db.Create(&ev).Error)
	customer := models.Customer{Name: "Com os dois"}
	require.NoError(t, db.Create(&customer).Error)
	testutil.SetCustomerCredit(t, db, customer.ID, "25")
	require.NoError(t, db.Create(&models.Order{
		CustomerID:  customer.ID,
		EventID:     ev.ID,
		OrderAmount: decimal.RequireFromString("40"),
		PaidValue:   decimal.RequireFromString("10"),
	}).Error)

	app := newCreditAPITestApp(db, creditAPITestOptions{})
	status, body := apiTestGet(t, app, "/api/debits")
	require.Equal(t, fiber.StatusOK, status, string(body))

	var debits []struct {
		Credit json.RawMessage `json:"credit"`
		Total  json.RawMessage `json:"total"`
	}
	require.NoError(t, json.Unmarshal(body, &debits))
	require.Len(t, debits, 1)
	assertJSONRawDecimal(t, debits[0].Credit, "25")
	assertJSONRawDecimal(t, debits[0].Total, "30")
}

func TestGetDebits_lists_credit_only_customers_when_balance_is_positive(t *testing.T) {
	db := testutil.OpenSQLite(t)
	ev := models.Event{Name: "Almoço", Open: true}
	require.NoError(t, db.Create(&ev).Error)
	customer := models.Customer{Name: "Só saldo"}
	require.NoError(t, db.Create(&customer).Error)
	testutil.SetCustomerCredit(t, db, customer.ID, "25")

	app := newCreditAPITestApp(db, creditAPITestOptions{})
	status, body := apiTestGet(t, app, "/api/debits")
	require.Equal(t, fiber.StatusOK, status, string(body))

	var debits []struct {
		Customer struct {
			Name string `json:"name"`
		} `json:"customer"`
		Total  json.RawMessage `json:"total"`
		Credit json.RawMessage `json:"credit"`
		Orders []any          `json:"orders"`
	}
	require.NoError(t, json.Unmarshal(body, &debits))
	require.Len(t, debits, 1)
	assert.Equal(t, "Só saldo", debits[0].Customer.Name)
	assertJSONRawDecimal(t, debits[0].Total, "0")
	assertJSONRawDecimal(t, debits[0].Credit, "25")
	assert.Empty(t, debits[0].Orders)
}