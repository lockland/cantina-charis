package controllers

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestOrderCreditExploratory simula a jornada do operador: login, abrir caixa,
// registrar pedido com troco em crédito, conferir Em Aberto e quitar metade com crédito.
// Rode com a mesma senha do processo: ADMIN_PASSWORD= go test -run Exploratory ./controllers -v
func TestOrderCreditExploratory(t *testing.T) {
	if testing.Short() {
		t.Skip("teste exploratório não roda com -short")
	}

	db := testutil.OpenSQLite(t)
	app := newCreditAPITestApp(db, creditAPITestOptions{ProductionAuth: true})

	logStep := func(format string, args ...any) {
		t.Helper()
		t.Logf("exploratório — "+format, args...)
	}

	logStep("login admin (Basic Auth) e sessão autorizada")
	status, meBody := apiTestGet(t, app, "/api/auth/me")
	require.Equal(t, fiber.StatusOK, status, string(meBody))
	var me struct {
		Role     string `json:"role"`
		Username string `json:"username"`
	}
	require.NoError(t, json.Unmarshal(meBody, &me))
	assert.Equal(t, "admin", me.Role)
	assert.Equal(t, "admin", me.Username)
	logStep("autenticado como %s (%s)", me.Username, me.Role)

	logStep("abrir caixa do dia")
	status, eventBody := apiTestPost(t, app, "/api/events", `{
		"event_name": "Exploratório crédito",
		"open_amount": 100,
		"is_open": true
	}`)
	require.Equal(t, fiber.StatusOK, status, string(eventBody))
	var event struct {
		ID int `json:"event_id"`
	}
	require.NoError(t, json.Unmarshal(eventBody, &event))
	require.NotZero(t, event.ID)
	logStep("evento aberto id=%d", event.ID)

	logStep("cadastrar produto no cardápio")
	status, productBody := apiTestPost(t, app, "/api/products", `{
		"product_name": "Suco exploratório",
		"product_price": 40,
		"enabled": true
	}`)
	require.Equal(t, fiber.StatusOK, status, string(productBody))
	var product struct {
		ID int `json:"product_id"`
	}
	require.NoError(t, json.Unmarshal(productBody, &product))
	require.NotZero(t, product.ID)

	status, enabledBody := apiTestGet(t, app, "/api/products/enabled")
	require.Equal(t, fiber.StatusOK, status, string(enabledBody))
	assert.Contains(t, string(enabledBody), "Suco exploratório")
	logStep("produto id=%d visível no caixa", product.ID)

	logStep("caixa: pedido quitado com troco virando crédito (pago 100, total 40)")
	firstOrderPayload := fmt.Sprintf(`{
		"event_id": %d,
		"customer_name": "Cliente Exploratório",
		"customer_paid_value": 100,
		"order_amount": 40,
		"leave_change_as_credit": true,
		"take_away": true,
		"observation": "mesa fundo",
		"products": [{"id": %d, "name": "Suco exploratório", "quantity": 1, "price": 40, "total": 40}]
	}`, event.ID, product.ID)
	status, order1Body := apiTestPost(t, app, "/api/orders", firstOrderPayload)
	require.Equal(t, fiber.StatusOK, status, string(order1Body))
	var order1 struct {
		CustomerID  int    `json:"customer_id"`
		Observation string `json:"observation"`
	}
	require.NoError(t, json.Unmarshal(order1Body, &order1))
	assert.Equal(t, "Levar\nmesa fundo", order1.Observation)
	logStep("pedido 1 registrado; cliente id=%d; observação com Levar", order1.CustomerID)

	status, balanceBody := apiTestGet(t, app, "/api/credits/balance?customer_name=Cliente%20Explorat%C3%B3rio")
	require.Equal(t, fiber.StatusOK, status, string(balanceBody))
	assertJSONDecimalField(t, balanceBody, "unused_credit", "60")
	logStep("saldo de crédito R$ 60 após troco")

	logStep("caixa: segundo pedido em aberto (total 80, sem pagamento)")
	secondOrderPayload := fmt.Sprintf(`{
		"event_id": %d,
		"customer_name": "Cliente Exploratório",
		"customer_paid_value": 0,
		"order_amount": 80,
		"leave_change_as_credit": false,
		"products": [{"id": %d, "name": "Suco exploratório", "quantity": 2, "price": 40, "total": 80}]
	}`, event.ID, product.ID)
	status, order2Body := apiTestPost(t, app, "/api/orders", secondOrderPayload)
	require.Equal(t, fiber.StatusOK, status, string(order2Body))
	assertJSONDecimalField(t, order2Body, "paid_value", "60")
	logStep("pedido 2: crédito abateu R$ 60 automaticamente: %s", string(order2Body))

	status, balanceBody = apiTestGet(t, app, "/api/credits/balance?customer_name=Cliente%20Explorat%C3%B3rio")
	require.Equal(t, fiber.StatusOK, status, string(balanceBody))
	assertJSONDecimalField(t, balanceBody, "unused_credit", "0")
	logStep("saldo de crédito zerado após o segundo pedido")

	status, debitsBody := apiTestGet(t, app, "/api/debits")
	require.Equal(t, fiber.StatusOK, status, string(debitsBody))
	logStep("Em Aberto: %s", string(debitsBody))

	var debits []struct {
		Total  json.RawMessage `json:"total"`
		Credit json.RawMessage `json:"credit"`
		Orders []struct {
			PaidValue   json.RawMessage `json:"paid_value"`
			OrderAmount json.RawMessage `json:"order_amount"`
		} `json:"orders"`
	}
	require.NoError(t, json.Unmarshal(debitsBody, &debits))
	require.Len(t, debits, 1)
	assertJSONRawDecimal(t, debits[0].Total, "20")
	assertJSONRawDecimal(t, debits[0].Credit, "0")
	assertJSONRawDecimal(t, debits[0].Orders[0].PaidValue, "60")
	assertJSONRawDecimal(t, debits[0].Orders[0].OrderAmount, "80")
	logStep("estado final ok: falta R$ 20 no pedido; crédito foi usado no lançamento")
}