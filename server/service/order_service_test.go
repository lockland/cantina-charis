package service

import (
	"testing"

	"github.com/lockland/cantina-charis/server/internal/testutil"
	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestPlacementMayConsumeCreditAutomatically(t *testing.T) {
	assert.False(t, placementMayConsumeCreditAutomatically(RegisterPayment{CashReceived: dec("10")}, dec("0")))
	assert.False(t, placementMayConsumeCreditAutomatically(RegisterPayment{}, dec("5")))
	assert.True(t, placementMayConsumeCreditAutomatically(RegisterPayment{}, dec("0")))
}

func TestOrderService_PlaceOrder(t *testing.T) {
	t.Run("given new customer name and lines when placing order then persists customer and order", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "E", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		p := models.Product{Name: "P", Price: dec("1")}
		require.NoError(t, db.Create(&p).Error)
		repo := repository.NewOrderRepository(db)
		svc := NewOrderService(repo, repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		order := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("10"),
			PaidValue:   dec("0"),
		}
		lines := []models.OrderProduct{{ProductID: p.ID, ProductQuantity: 2}}
		require.NoError(t, svc.PlaceOrder("NewCust", &order, lines))
		assert.NotZero(t, order.ID)
		assert.Equal(t, "NewCust", order.Customer.Name)
		var cust models.Customer
		require.NoError(t, db.Where("name = ?", "NewCust").First(&cust).Error)
		assert.Equal(t, cust.ID, order.CustomerID)
	})

	t.Run("given closed event when placing order then event closed error", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Closed"}
		require.NoError(t, db.Create(&ev).Error)
		// Explicit close: GORM may omit Open=false on insert when column has default:true.
		require.NoError(t, db.Model(&models.Event{}).Where("id = ?", ev.ID).Update("open", false).Error)
		p := models.Product{Name: "P2", Price: dec("1")}
		require.NoError(t, db.Create(&p).Error)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		order := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("5"),
			PaidValue:   dec("0"),
		}
		lines := []models.OrderProduct{{ProductID: p.ID, ProductQuantity: 1}}
		err := svc.PlaceOrder("C", &order, lines)
		assert.ErrorIs(t, err, ErrEventClosed)
	})

	t.Run("given unused credit when placing a fully paid order then the credit stays untouched", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "E", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		customer := models.Customer{Name: "Vera"}
		require.NoError(t, db.Create(&customer).Error)
		testutil.SetCustomerCredit(t, db, customer.ID, "100")
		product := models.Product{Name: "P3", Price: dec("1")}
		require.NoError(t, db.Create(&product).Error)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		order := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("20"),
			PaidValue:   dec("20"),
		}
		lines := []models.OrderProduct{{ProductID: product.ID, ProductQuantity: 1}}
		require.NoError(t, svc.PlaceOrder("Vera", &order, lines))
		assert.True(t, order.PaidValue.Equal(dec("20")))

		balance, err := repository.NewCreditRepository(db).UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(dec("100")))
	})

	t.Run("given takeaway and change left as credit then the note is prefixed and customer balance rises", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "E", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "P4", Price: dec("1")}
		require.NoError(t, db.Create(&product).Error)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		order := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("20"),
			PaidValue:   dec("20"),
			Observation: "sem cebola",
		}
		lines := []models.OrderProduct{{ProductID: product.ID, ProductQuantity: 1}}
		require.NoError(t, svc.PlaceRegisteredOrder("Vera", &order, lines, RegisterPayment{
			TakeAway:            true,
			LeaveChangeAsCredit: true,
			CashReceived:        dec("50"),
		}))
		assert.Equal(t, "Levar\nsem cebola", order.Observation)
		assert.True(t, order.PaidValue.Equal(dec("20")))

		balance, err := repository.NewCreditRepository(db).UnusedBalance(order.CustomerID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(dec("30")))
	})

	t.Run("given troco as credit on a paid order then a later unpaid order auto uses available credit", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "Prato", Price: dec("1")}
		require.NoError(t, db.Create(&product).Error)
		orderRepo := repository.NewOrderRepository(db)
		creditRepo := repository.NewCreditRepository(db)
		orderSvc := NewOrderService(orderRepo, repository.NewEventRepository(db), NewCreditService(creditRepo))
		lines := []models.OrderProduct{{ProductID: product.ID, ProductQuantity: 1}}

		first := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("40"),
			PaidValue:   dec("40"),
		}
		require.NoError(t, orderSvc.PlaceRegisteredOrder("Douglas", &first, lines, RegisterPayment{
			LeaveChangeAsCredit: true,
			CashReceived:        dec("100"),
		}))

		balance, err := creditRepo.UnusedBalance(first.CustomerID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(dec("60")), "troco de 100 pago em pedido de 40 vira 60 de crédito")

		second := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("80"),
			PaidValue:   dec("0"),
		}
		require.NoError(t, orderSvc.PlaceOrder("Douglas", &second, lines))
		assert.True(t, second.PaidValue.Equal(dec("60")))

		var openOrder models.Order
		require.NoError(t, db.First(&openOrder, second.ID).Error)
		assert.True(t, openOrder.PaidValue.Equal(dec("60")))
		assert.True(t, openOrder.OrderAmount.Sub(openOrder.PaidValue).Equal(dec("20")))

		balance, err = creditRepo.UnusedBalance(second.CustomerID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(dec("0")))

	})

	t.Run("given open debt when placing unpaid order then credit covers only the new order not the old debt", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		customer := models.Customer{Name: "Maria"}
		require.NoError(t, db.Create(&customer).Error)
		testutil.SetCustomerCredit(t, db, customer.ID, "50")
		product := models.Product{Name: "Prato", Price: dec("1")}
		require.NoError(t, db.Create(&product).Error)
		oldDebt := models.Order{
			CustomerID:  customer.ID,
			EventID:     ev.ID,
			OrderAmount: dec("30"),
			PaidValue:   dec("10"),
		}
		require.NoError(t, db.Create(&oldDebt).Error)

		svc := NewOrderService(
			repository.NewOrderRepository(db),
			repository.NewEventRepository(db),
			NewCreditService(repository.NewCreditRepository(db)),
		)
		lines := []models.OrderProduct{{ProductID: product.ID, ProductQuantity: 1}}

		unpaid := models.Order{EventID: ev.ID, OrderAmount: dec("40"), PaidValue: dec("0")}
		require.NoError(t, svc.PlaceOrder("Maria", &unpaid, lines))
		assert.True(t, unpaid.PaidValue.Equal(dec("40")))

		var reloadedOld models.Order
		require.NoError(t, db.First(&reloadedOld, oldDebt.ID).Error)
		assert.True(t, reloadedOld.PaidValue.Equal(dec("10")))

		balance, err := repository.NewCreditRepository(db).UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(dec("10")))
	})

	t.Run("given open debt when placing paid order then credit is not used", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "Almoço", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		customer := models.Customer{Name: "João"}
		require.NoError(t, db.Create(&customer).Error)
		testutil.SetCustomerCredit(t, db, customer.ID, "50")
		product := models.Product{Name: "Prato", Price: dec("1")}
		require.NoError(t, db.Create(&product).Error)
		require.NoError(t, db.Create(&models.Order{
			CustomerID:  customer.ID,
			EventID:     ev.ID,
			OrderAmount: dec("30"),
			PaidValue:   dec("0"),
		}).Error)

		svc := NewOrderService(
			repository.NewOrderRepository(db),
			repository.NewEventRepository(db),
			NewCreditService(repository.NewCreditRepository(db)),
		)
		lines := []models.OrderProduct{{ProductID: product.ID, ProductQuantity: 1}}

		paid := models.Order{EventID: ev.ID, OrderAmount: dec("20"), PaidValue: dec("20")}
		require.NoError(t, svc.PlaceRegisteredOrder("João", &paid, lines, RegisterPayment{
			CashReceived: dec("20"),
		}))
		assert.True(t, paid.PaidValue.Equal(dec("20")))

		balance, err := repository.NewCreditRepository(db).UnusedBalance(customer.ID)
		require.NoError(t, err)
		assert.True(t, balance.Equal(dec("50")))
	})

	t.Run("given troco as credit without overpay then change credit is refused", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "E", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		product := models.Product{Name: "P5", Price: dec("1")}
		require.NoError(t, db.Create(&product).Error)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		order := models.Order{
			EventID:     ev.ID,
			OrderAmount: dec("20"),
			PaidValue:   dec("20"),
		}
		lines := []models.OrderProduct{{ProductID: product.ID, ProductQuantity: 1}}
		err := svc.PlaceRegisteredOrder("Vera", &order, lines, RegisterPayment{
			LeaveChangeAsCredit: true,
			CashReceived:        dec("20"),
		})
		assert.ErrorIs(t, err, ErrChangeCreditWithoutChange)
	})
}

func TestOrderService_PayOrderFull(t *testing.T) {
	t.Run("given no order for id when paying full then record not found", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		_, err := svc.PayOrderFull(999)
		assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})

	t.Run("given order already fully paid when paying full then already fully paid error", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "E2", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		c := models.Customer{Name: "C2"}
		require.NoError(t, db.Create(&c).Error)
		order := models.Order{
			EventID:     ev.ID,
			CustomerID:  c.ID,
			OrderAmount: dec("10"),
			PaidValue:   dec("10"),
		}
		require.NoError(t, db.Create(&order).Error)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		_, err := svc.PayOrderFull(order.ID)
		assert.ErrorIs(t, err, ErrOrderAlreadyFullyPaid)
	})

	t.Run("given partially paid order when paying full then paid value equals order amount", func(t *testing.T) {
		db := testutil.OpenSQLite(t)
		ev := models.Event{Name: "E3", Open: true}
		require.NoError(t, db.Create(&ev).Error)
		c := models.Customer{Name: "C3"}
		require.NoError(t, db.Create(&c).Error)
		order := models.Order{
			EventID:     ev.ID,
			CustomerID:  c.ID,
			OrderAmount: dec("10"),
			PaidValue:   dec("3"),
		}
		require.NoError(t, db.Create(&order).Error)
		svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
		out, err := svc.PayOrderFull(order.ID)
		require.NoError(t, err)
		require.NotNil(t, out)
		assert.True(t, out.PaidValue.Equal(dec("10")))
		var reload models.Order
		require.NoError(t, db.First(&reload, order.ID).Error)
		assert.True(t, reload.PaidValue.Equal(dec("10")))
	})
}

func TestOrderService_ListActiveOrdersForCashRegister(t *testing.T) {
	db := testutil.OpenSQLite(t)
	ev1 := models.Event{Name: "CashA", Open: true}
	ev2 := models.Event{Name: "CashB", Open: true}
	require.NoError(t, db.Create(&ev1).Error)
	require.NoError(t, db.Create(&ev2).Error)
	c := models.Customer{Name: "CustCash"}
	require.NoError(t, db.Create(&c).Error)
	active := models.Order{EventID: ev1.ID, CustomerID: c.ID, OrderAmount: dec("15"), PaidValue: dec("5"), Deliveried: false}
	other := models.Order{EventID: ev2.ID, CustomerID: c.ID, OrderAmount: dec("25"), PaidValue: dec("0"), Deliveried: false}
	require.NoError(t, db.Create(&active).Error)
	require.NoError(t, db.Create(&other).Error)

	svc := NewOrderService(repository.NewOrderRepository(db), repository.NewEventRepository(db), NewCreditService(repository.NewCreditRepository(db)))
	got, err := svc.ListActiveOrdersForCashRegister(ev1.ID)
	require.NoError(t, err)
	assert.Len(t, got, 2)
	assert.ElementsMatch(t, []int{active.ID, other.ID}, []int{got[0].ID, got[1].ID})
}
