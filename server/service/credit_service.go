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

// UseCustomerCredit abate crédito manualmente (Em Aberto), nos pedidos em aberto do mais antigo ao mais novo.
// No caixa, pedido sem pagamento usa ApplyUnusedCreditToOrderTx só no pedido recém-lançado.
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

// UnusedBalances returns credit_balance for each customer id.
func (s *CreditService) UnusedBalances(customerIDs []int) (map[int]decimal.Decimal, error) {
	return s.CreditRepository.UnusedBalances(customerIDs)
}

// ZeroCustomerCredit removes all unused credit for the customer (adjustment from Em Aberto).
func (s *CreditService) ZeroCustomerCredit(customerID int) error {
	return s.Transaction(func(tx *gorm.DB) error {
		if _, err := s.FindCustomerByIDTx(tx, customerID); err != nil {
			return mapCreditCustomerErr(err)
		}
		return s.ZeroCreditBalanceTx(tx, customerID)
	})
}

func mapCreditCustomerErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrCreditCustomerNotFound
	}
	return err
}

func mapDeductCreditErr(err error) error {
	if errors.Is(err, repository.ErrInsufficientCreditBalance) {
		return ErrCreditInsufficient
	}
	return err
}

// ApplyUnusedCreditToOrderTx abate credit_balance só neste pedido (nunca nos débitos mais antigos).
func (s *CreditService) ApplyUnusedCreditToOrderTx(tx *gorm.DB, customerID int, order *models.Order) (decimal.Decimal, error) {
	residual := order.OrderAmount.Sub(order.PaidValue)
	if !residual.GreaterThan(decimal.Zero) {
		return decimal.Zero, nil
	}
	available, err := s.UnusedBalanceTx(tx, customerID)
	if err != nil {
		return decimal.Zero, err
	}
	if !available.GreaterThan(decimal.Zero) {
		return decimal.Zero, nil
	}
	toApply := available
	if toApply.GreaterThan(residual) {
		toApply = residual
	}
	newPaid := order.PaidValue.Add(toApply)
	if err := s.UpdateOrderPaidValueTx(tx, order.ID, newPaid); err != nil {
		return decimal.Zero, err
	}
	if err := s.DeductCreditBalanceTx(tx, customerID, toApply); err != nil {
		return decimal.Zero, mapDeductCreditErr(err)
	}
	order.PaidValue = newPaid
	return toApply, nil
}

// AddTrocoAsCreditTx stores change on the customer's credit_balance.
func (s *CreditService) AddTrocoAsCreditTx(tx *gorm.DB, customerID int, change decimal.Decimal) error {
	return s.AddCreditBalanceTx(tx, customerID, change)
}

func (s *CreditService) useCustomerCreditTx(tx *gorm.DB, customerID int, amount decimal.Decimal) (decimal.Decimal, error) {
	customer, err := s.FindCustomerWithOpenOrdersTx(tx, customerID)
	if err != nil {
		return decimal.Zero, mapCreditCustomerErr(err)
	}
	available, err := s.UnusedBalanceTx(tx, customerID)
	if err != nil {
		return decimal.Zero, err
	}
	if amount.GreaterThan(available) {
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
	beforePaid := make([]decimal.Decimal, len(orders))
	for i := range orders {
		beforePaid[i] = orders[i].PaidValue
	}
	orders.ApplyPaymentValue(toApply)
	applied := decimal.Zero
	for i := range orders {
		delta := orders[i].PaidValue.Sub(beforePaid[i])
		if !delta.GreaterThan(decimal.Zero) {
			continue
		}
		if err := s.UpdateOrderPaidValueTx(tx, orders[i].ID, orders[i].PaidValue); err != nil {
			return decimal.Zero, err
		}
		applied = applied.Add(delta)
	}
	if applied.IsZero() {
		return decimal.Zero, nil
	}
	if err := s.DeductCreditBalanceTx(tx, customerID, applied); err != nil {
		return decimal.Zero, mapDeductCreditErr(err)
	}
	return applied, nil
}