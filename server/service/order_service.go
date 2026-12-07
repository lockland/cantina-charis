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

// PlaceRegisteredOrder saves the order and, when asked, the change left as credit.
// Takeaway is written by the server onto the observation. Unused credit covers what cash did not pay.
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
	grantFromChange := s.changeLeftAsCredit(order, payment)
	if payment.LeaveChangeAsCredit && grantFromChange == nil {
		return ErrChangeCreditWithoutChange
	}
	var applyCredit repository.OrderCreateHook
	if s.credit != nil {
		customerID := order.CustomerID
		applyCredit = func(tx *gorm.DB, saved *models.Order) error {
			_, err := s.credit.ApplyUnusedCreditToOrderTx(tx, customerID, saved)
			return err
		}
	}
	return s.CreateOrderWithLines(order, lines, grantFromChange, applyCredit)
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

// changeLeftAsCredit is the extra cash the customer asked to keep as credit.
// The amount is negative because that credit is a debt of the house. The order paid value is not changed.
func (s *OrderService) changeLeftAsCredit(order *models.Order, payment RegisterPayment) *models.CustomerCreditMovement {
	if s.credit == nil || !payment.LeaveChangeAsCredit {
		return nil
	}
	change := payment.CashReceived.Sub(order.OrderAmount).Round(2)
	if !change.GreaterThan(decimal.Zero) {
		return nil
	}
	return &models.CustomerCreditMovement{
		CustomerID: order.CustomerID,
		EventID:    order.EventID,
		Amount:     change.Neg(),
		Direction:  models.CreditDirectionGrant,
	}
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
