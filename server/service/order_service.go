package service

import (
	"strings"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// OrderService coordinates order placement; persistence stays on OrderRepository.
type OrderService struct {
	*repository.OrderRepository
	*repository.EventRepository
	credit *CreditService
}

// NewOrderService wraps the order repository.
func NewOrderService(orderRepo *repository.OrderRepository, eventRepo *repository.EventRepository, credit *CreditService) *OrderService {
	return &OrderService{
		OrderRepository: orderRepo,
		EventRepository: eventRepo,
		credit:          credit,
	}
}

// RegisterPayment is what the cashier decided on the observation screen.
// CashReceived is the amount typed before it is capped at the order total.
type RegisterPayment struct {
	TakeAway            bool
	LeaveChangeAsCredit bool
	CashReceived        decimal.Decimal
}

// PlaceOrder ensures the customer exists, then persists the order and lines.
func (s *OrderService) PlaceOrder(customerName string, order *models.Order, lines []models.OrderProduct) error {
	return s.PlaceRegisteredOrder(customerName, order, lines, RegisterPayment{})
}

// PlaceRegisteredOrder saves the order and, when asked, the change left as credit on the customer.
// No lançamento, o saldo de crédito só abate automaticamente neste pedido quando o caixa não registrou pagamento.
// Quitar débitos antigos com crédito é sempre manual, em Em Aberto.
func (s *OrderService) PlaceRegisteredOrder(customerName string, order *models.Order, lines []models.OrderProduct, payment RegisterPayment) error {
	if err := ensureEventOpenForCreate(s.EventRepository, order.EventID); err != nil {
		return err
	}

	err := s.FirstOrCreateCustomerByName(customerName, &order.Customer)
	if err != nil {
		return err
	}
	order.CustomerID = order.Customer.ID
	order.Observation = observationWithTakeaway(order.Observation, payment.TakeAway)

	troco := trocoLeftAsCredit(payment, order.OrderAmount)
	if payment.LeaveChangeAsCredit && !troco.GreaterThan(decimal.Zero) {
		return ErrChangeCreditWithoutChange
	}

	applyCreditOnThisOrder := placementMayConsumeCreditAutomatically(payment, order.PaidValue)

	var afterSave repository.OrderCreateHook
	if s.credit != nil {
		customerID := order.CustomerID
		changeToStore := troco
		applyCredit := applyCreditOnThisOrder
		afterSave = func(tx *gorm.DB, saved *models.Order) error {
			if applyCredit {
				if _, err := s.credit.ApplyUnusedCreditToOrderTx(tx, customerID, saved); err != nil {
					return err
				}
			}
			return s.credit.AddTrocoAsCreditTx(tx, customerID, changeToStore)
		}
	}

	return s.CreateOrderWithLines(order, lines, afterSave)
}

// placementMayConsumeCreditAutomatically is true only for a fiado deste pedido (nada recebido no caixa neste lançamento).
func placementMayConsumeCreditAutomatically(payment RegisterPayment, paidOnThisOrder decimal.Decimal) bool {
	if paidOnThisOrder.GreaterThan(decimal.Zero) {
		return false
	}
	if payment.CashReceived.GreaterThan(decimal.Zero) {
		return false
	}
	return true
}

// observationWithTakeaway prefixes the kitchen note when the order is to go.
func observationWithTakeaway(typed string, takeaway bool) string {
	typed = strings.TrimSpace(typed)
	if !takeaway {
		return typed
	}
	if typed == "" {
		return "Levar"
	}
	return "Levar\n" + typed
}

func trocoLeftAsCredit(payment RegisterPayment, orderAmount decimal.Decimal) decimal.Decimal {
	if !payment.LeaveChangeAsCredit {
		return decimal.Zero
	}
	change := payment.CashReceived.Sub(orderAmount).Round(2)
	if change.GreaterThan(decimal.Zero) {
		return change
	}
	return decimal.Zero
}

// PayOrderFull loads the order, rejects if already fully paid, sets paid_value to order_amount, and persists.
func (s *OrderService) PayOrderFull(orderID int) (*models.Order, error) {
	order := &models.Order{}
	if err := s.FindOrderByID(order, orderID); err != nil {
		return nil, err
	}
	if order.PaidValue.GreaterThanOrEqual(order.OrderAmount) {
		return nil, ErrOrderAlreadyFullyPaid
	}
	order.PaidValue = order.OrderAmount
	if err := s.SaveOrder(order); err != nil {
		return nil, err
	}
	return order, nil
}

// ListActiveOrdersForCashRegister returns orders for the cash register view of the open event.
func (s *OrderService) ListActiveOrdersForCashRegister(eventID int) ([]models.Order, error) {
	return s.FindActiveOrdersForCashRegister(repository.CashRegisterEventID(eventID))
}