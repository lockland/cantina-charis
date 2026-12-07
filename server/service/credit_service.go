package service

import (
	"errors"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CreditService holds the advance-payment rules. Persistence stays on the repository.
type CreditService struct {
	*repository.CreditRepository
}

// NewCreditService builds a service backed by the given repository.
func NewCreditService(repo *repository.CreditRepository) *CreditService {
	return &CreditService{CreditRepository: repo}
}

// UseCustomerCredit applies amount to the customer's open orders, oldest first.
// The applied value is the smaller of amount and what the orders still owe:
// credit past the debt would have no order to attach to, so that part stays unused.
// It returns the amount actually written as uses.
func (s *CreditService) UseCustomerCredit(customerID int, amount decimal.Decimal) (decimal.Decimal, error) {
	if !amount.GreaterThan(decimal.Zero) {
		return decimal.Zero, ErrCreditAmountNotPositive
	}
	applied := decimal.Zero
	err := s.Transaction(func(tx *gorm.DB) error {
		var err error
		applied, err = s.useCustomerCreditTx(tx, customerID, amount)
		return err
	})
	if err != nil {
		return decimal.Zero, err
	}
	return applied, nil
}

// UnusedBalances returns the positive credit still available for each customer.
// A customer with no movements is present with zero.
func (s *CreditService) UnusedBalances(customerIDs []int) (map[int]decimal.Decimal, error) {
	return s.CreditRepository.UnusedBalances(customerIDs)
}

// ListCreditPositions returns the three readings for customers who have received credit.
func (s *CreditService) ListCreditPositions() (CreditLists, error) {
	customerIDs, err := s.ListCustomerIDsWithGrant()
	if err != nil {
		return emptyCreditLists(), err
	}
	if len(customerIDs) == 0 {
		return emptyCreditLists(), nil
	}
	customers, err := s.ListCustomersByIDs(customerIDs)
	if err != nil {
		return emptyCreditLists(), err
	}
	movements, err := s.ListMovementsForCustomers(customerIDs)
	if err != nil {
		return emptyCreditLists(), err
	}
	orders, err := s.ListOrdersForCustomers(customerIDs)
	if err != nil {
		return emptyCreditLists(), err
	}
	return buildCreditLists(customers, movements, orders), nil
}

func mapCreditCustomerErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrCreditCustomerNotFound
	}
	return err
}

// ApplyUnusedCreditToOrderTx raises paid_value using the customer's unused credit, up to what the order still owes.
func (s *CreditService) ApplyUnusedCreditToOrderTx(tx *gorm.DB, customerID int, order *models.Order) (decimal.Decimal, error) {
	residual := order.OrderAmount.Sub(order.PaidValue)
	if !residual.GreaterThan(decimal.Zero) {
		return decimal.Zero, nil
	}
	movements, err := s.ListMovementsByCustomerTx(tx, customerID)
	if err != nil {
		return decimal.Zero, err
	}
	available := movements.UnusedBalance()
	if !available.GreaterThan(decimal.Zero) {
		return decimal.Zero, nil
	}
	toApply := available
	if toApply.GreaterThan(residual) {
		toApply = residual
	}
	orders := models.Orders{*order}
	applied, err := s.persistCreditUseTx(tx, customerID, orders, toApply)
	if err != nil {
		return decimal.Zero, err
	}
	*order = orders[0]
	return applied, nil
}

func (s *CreditService) useCustomerCreditTx(tx *gorm.DB, customerID int, amount decimal.Decimal) (decimal.Decimal, error) {
	customer, err := s.FindCustomerWithOpenOrdersTx(tx, customerID)
	if err != nil {
		return decimal.Zero, mapCreditCustomerErr(err)
	}
	movements, err := s.ListMovementsByCustomerTx(tx, customerID)
	if err != nil {
		return decimal.Zero, err
	}
	if amount.GreaterThan(movements.UnusedBalance()) {
		return decimal.Zero, ErrCreditInsufficient
	}
	if len(customer.Orders) == 0 {
		return decimal.Zero, ErrCreditNoOutstanding
	}
	toApply := amount
	residual := customer.Orders.ResidualValue()
	if toApply.GreaterThan(residual) {
		toApply = residual
	}
	if !toApply.GreaterThan(decimal.Zero) {
		return decimal.Zero, ErrCreditNoOutstanding
	}
	return s.persistCreditUseTx(tx, customerID, customer.Orders, toApply)
}

func (s *CreditService) persistCreditUseTx(tx *gorm.DB, customerID int, orders models.Orders, toApply decimal.Decimal) (decimal.Decimal, error) {
	before := make([]decimal.Decimal, len(orders))
	for i := range orders {
		before[i] = orders[i].PaidValue
	}
	orders.ApplyPaymentValue(toApply)
	applied := decimal.Zero
	for i := range orders {
		delta := orders[i].PaidValue.Sub(before[i])
		if !delta.GreaterThan(decimal.Zero) {
			continue
		}
		if err := s.UpdateOrderPaidValueTx(tx, orders[i].ID, orders[i].PaidValue); err != nil {
			return decimal.Zero, err
		}
		orderID := orders[i].ID
		err := s.CreateMovementTx(tx, &models.CustomerCreditMovement{
			CustomerID: customerID,
			EventID:    orders[i].EventID,
			OrderID:    &orderID,
			Amount:     delta,
			Direction:  models.CreditDirectionUse,
		})
		if err != nil {
			return decimal.Zero, err
		}
		applied = applied.Add(delta)
	}
	return applied, nil
}
