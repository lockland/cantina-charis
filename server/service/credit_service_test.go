package service

import (
	"testing"
	"time"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func creditDec(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

func newCreditService(t *testing.T) (*CreditService, *gorm.DB) {
	t.Helper()
	db := testutil.OpenSQLite(t)
	return NewCreditService(repository.NewCreditRepository(db)), db
}

func createOpenEvent(t *testing.T, db *gorm.DB, name string) models.Event {
	t.Helper()
	event := models.Event{Name: name, Open: true}
	require.NoError(t, db.Create(&event).Error)
	return event
}

func createCustomer(t *testing.T, db *gorm.DB, name string) models.Customer {
	t.Helper()
	customer := models.Customer{Name: name}
	require.NoError(t, db.Create(&customer).Error)
	return customer
}

func createOrder(t *testing.T, db *gorm.DB, customer models.Customer, event models.Event, amount string, createdAt time.Time) models.Order {
	t.Helper()
	order := models.Order{
		CustomerID:  customer.ID,
		EventID:     event.ID,
		OrderAmount: creditDec(amount),
		PaidValue:   decimal.Zero,
		CreatedAt:   createdAt,
	}
	require.NoError(t, db.Create(&order).Error)
	return order
}

// createTrocoAsCredit inserts the same grant row the caixa writes when troco vira crédito.
func createTrocoAsCredit(t *testing.T, db *gorm.DB, customer models.Customer, event models.Event, change string) {
	t.Helper()
	changeAmount := creditDec(change)
	require.True(t, changeAmount.GreaterThan(decimal.Zero))
	require.NoError(t, db.Create(&models.CustomerCreditMovement{
		CustomerID: customer.ID,
		EventID:    event.ID,
		Amount:     changeAmount.Neg(),
		Direction:  models.CreditDirectionGrant,
	}).Error)
}

func TestCreditService_UnusedBalances(t *testing.T) {
	t.Run("given grants and uses when batching then each customer gets the net balance", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		withCredit := createCustomer(t, db, "Ana")
		onlyGrant := createCustomer(t, db, "Bia")
		noMovements := createCustomer(t, db, "Célia")
		createTrocoAsCredit(t, db, withCredit, event, "50")
		createTrocoAsCredit(t, db, onlyGrant, event, "20")
		order := createOrder(t, db, withCredit, event, "15", time.Now())
		_, err := svc.UseCustomerCredit(withCredit.ID, creditDec("15"))
		require.NoError(t, err)
		require.NotZero(t, order.ID)

		balances, err := svc.UnusedBalances([]int{withCredit.ID, onlyGrant.ID, noMovements.ID})
		require.NoError(t, err)
		assert.True(t, balances[withCredit.ID].Equal(creditDec("35")))
		assert.True(t, balances[onlyGrant.ID].Equal(creditDec("20")))
		assert.True(t, balances[noMovements.ID].Equal(decimal.Zero))
	})
}

func TestCreditService_ListCreditPositions(t *testing.T) {
	t.Run("given troco as credit when listing then the customer has unused balance", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "50")

		lists, err := svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		assert.Equal(t, customer.ID, lists.Unused[0].Customer.ID)
		assert.True(t, lists.Unused[0].UnusedCredit.Equal(creditDec("50")))
		assert.Empty(t, lists.ConsumedPaid)
		assert.Empty(t, lists.ConsumedUnpaid)
	})
}

func TestCreditService_UseCustomerCredit(t *testing.T) {
	t.Run("given two open orders when using part of the credit then the oldest order takes it", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "100")
		now := time.Now()
		first := createOrder(t, db, customer, event, "80", now)
		second := createOrder(t, db, customer, event, "40", now.Add(time.Minute))

		applied, err := svc.UseCustomerCredit(customer.ID, creditDec("30"))
		require.NoError(t, err)
		assert.True(t, applied.Equal(creditDec("30")))

		var gotFirst, gotSecond models.Order
		require.NoError(t, db.First(&gotFirst, first.ID).Error)
		require.NoError(t, db.First(&gotSecond, second.ID).Error)
		assert.True(t, gotFirst.PaidValue.Equal(creditDec("30")))
		assert.True(t, gotSecond.PaidValue.Equal(decimal.Zero))

		lists, err := svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		assert.True(t, lists.Unused[0].UnusedCredit.Equal(creditDec("70")))
		assert.Empty(t, lists.ConsumedPaid)
		require.Len(t, lists.ConsumedUnpaid, 1)
		require.Len(t, lists.ConsumedUnpaid[0].Orders, 2)
	})

	t.Run("given a balance smaller than the request when using then the balance is refused", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "10")
		order := createOrder(t, db, customer, event, "50", time.Now())

		_, err := svc.UseCustomerCredit(customer.ID, creditDec("11"))
		assert.ErrorIs(t, err, ErrCreditInsufficient)

		var got models.Order
		require.NoError(t, db.First(&got, order.ID).Error)
		assert.True(t, got.PaidValue.Equal(decimal.Zero))
	})

	t.Run("given credit and no open order when using then there is nothing to pay", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "10")

		_, err := svc.UseCustomerCredit(customer.ID, creditDec("1"))
		assert.ErrorIs(t, err, ErrCreditNoOutstanding)

		lists, err := svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		assert.True(t, lists.Unused[0].UnusedCredit.Equal(creditDec("10")))
	})

	t.Run("given one open order when the use settles it then the order moves to consumed and paid", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "50")
		order := createOrder(t, db, customer, event, "20", time.Now())

		lists, err := svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		require.Len(t, lists.ConsumedUnpaid, 1)
		assert.Empty(t, lists.ConsumedPaid)

		applied, err := svc.UseCustomerCredit(customer.ID, creditDec("20"))
		require.NoError(t, err)
		assert.True(t, applied.Equal(creditDec("20")))

		lists, err = svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		assert.True(t, lists.Unused[0].UnusedCredit.Equal(creditDec("30")))
		assert.Empty(t, lists.ConsumedUnpaid)
		require.Len(t, lists.ConsumedPaid, 1)
		assert.Equal(t, order.ID, lists.ConsumedPaid[0].OrderID)
		assert.True(t, lists.ConsumedPaid[0].PaidByCredit.Equal(creditDec("20")))
	})

	t.Run("given a paid order and another open order when listing then the customer is in all three situations", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "50")
		now := time.Now()
		paid := createOrder(t, db, customer, event, "20", now)
		open := createOrder(t, db, customer, event, "15", now.Add(time.Minute))
		_, err := svc.UseCustomerCredit(customer.ID, creditDec("20"))
		require.NoError(t, err)

		lists, err := svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		assert.True(t, lists.Unused[0].UnusedCredit.Equal(creditDec("30")))
		require.Len(t, lists.ConsumedPaid, 1)
		assert.Equal(t, paid.ID, lists.ConsumedPaid[0].OrderID)
		require.Len(t, lists.ConsumedUnpaid, 1)
		require.Len(t, lists.ConsumedUnpaid[0].Orders, 1)
		assert.Equal(t, open.ID, lists.ConsumedUnpaid[0].Orders[0].OrderID)
		assert.True(t, lists.ConsumedUnpaid[0].UnusedCredit.Equal(creditDec("30")))
	})

	t.Run("given a request larger than the open orders when using then only the debt is taken", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		createTrocoAsCredit(t, db, customer, event, "50")
		createOrder(t, db, customer, event, "20", time.Now())

		applied, err := svc.UseCustomerCredit(customer.ID, creditDec("50"))
		require.NoError(t, err)
		assert.True(t, applied.Equal(creditDec("20")))

		lists, err := svc.ListCreditPositions()
		require.NoError(t, err)
		require.Len(t, lists.Unused, 1)
		assert.True(t, lists.Unused[0].UnusedCredit.Equal(creditDec("30")))
		require.Len(t, lists.ConsumedPaid, 1)
		assert.Empty(t, lists.ConsumedUnpaid)
	})
}