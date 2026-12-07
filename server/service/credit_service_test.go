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

func TestCreditService_UnusedBalances(t *testing.T) {
	t.Run("given grants and uses when batching then each customer gets the net balance", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		withCredit := createCustomer(t, db, "Ana")
		onlyGrant := createCustomer(t, db, "Bia")
		noMovements := createCustomer(t, db, "Célia")
		testutil.SetCustomerCredit(t, db, withCredit.ID, "50")
		testutil.SetCustomerCredit(t, db, onlyGrant.ID, "20")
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

func TestCreditService_UseCustomerCredit(t *testing.T) {
	t.Run("given two open orders when using part of the credit then the oldest order takes it", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		testutil.SetCustomerCredit(t, db, customer.ID, "100")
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

		balance, err := svc.UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(creditDec("70")))
	})

	t.Run("given a balance smaller than the request when using then the balance is refused", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		testutil.SetCustomerCredit(t, db, customer.ID, "10")
		order := createOrder(t, db, customer, event, "50", time.Now())

		_, err := svc.UseCustomerCredit(customer.ID, creditDec("11"))
		assert.ErrorIs(t, err, ErrCreditInsufficient)

		var got models.Order
		require.NoError(t, db.First(&got, order.ID).Error)
		assert.True(t, got.PaidValue.Equal(decimal.Zero))
	})

	t.Run("given credit and no open order when using then there is nothing to pay", func(t *testing.T) {
		svc, db := newCreditService(t)
		customer := createCustomer(t, db, "Ana")
		testutil.SetCustomerCredit(t, db, customer.ID, "10")

		_, err := svc.UseCustomerCredit(customer.ID, creditDec("1"))
		assert.ErrorIs(t, err, ErrCreditNoOutstanding)

		balance, err := svc.UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(creditDec("10")))
	})

	t.Run("given one open order when the use settles it then the order is paid and balance drops", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		testutil.SetCustomerCredit(t, db, customer.ID, "50")
		order := createOrder(t, db, customer, event, "20", time.Now())

		applied, err := svc.UseCustomerCredit(customer.ID, creditDec("20"))
		require.NoError(t, err)
		assert.True(t, applied.Equal(creditDec("20")))

		var got models.Order
		require.NoError(t, db.First(&got, order.ID).Error)
		assert.True(t, got.PaidValue.Equal(creditDec("20")))

		balance, err := svc.UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(creditDec("30")))
	})

	t.Run("given a request larger than the open orders when using then only the debt is taken", func(t *testing.T) {
		svc, db := newCreditService(t)
		event := createOpenEvent(t, db, "Almoço")
		customer := createCustomer(t, db, "Ana")
		testutil.SetCustomerCredit(t, db, customer.ID, "50")
		createOrder(t, db, customer, event, "20", time.Now())

		applied, err := svc.UseCustomerCredit(customer.ID, creditDec("50"))
		require.NoError(t, err)
		assert.True(t, applied.Equal(creditDec("20")))

		balance, err := svc.UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(creditDec("30")))
	})
}

func TestCreditService_ZeroCustomerCredit(t *testing.T) {
	t.Run("given positive balance when zeroing then credit_balance becomes zero", func(t *testing.T) {
		svc, db := newCreditService(t)
		customer := createCustomer(t, db, "Ana")
		testutil.SetCustomerCredit(t, db, customer.ID, "42")

		require.NoError(t, svc.ZeroCustomerCredit(customer.ID))

		balance, err := svc.UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(decimal.Zero))
	})

	t.Run("given unknown customer when zeroing then customer not found", func(t *testing.T) {
		svc, _ := newCreditService(t)
		err := svc.ZeroCustomerCredit(99999)
		assert.ErrorIs(t, err, ErrCreditCustomerNotFound)
	})
}