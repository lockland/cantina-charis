package service

import (
	"strings"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
)

// OrderService coordinates order placement; persistence stays on OrderRepository.
type OrderService struct {
	*repository.OrderRepository
	*repository.EventRepository
	credits *repository.CreditRepository
}

// NewOrderService wraps the order repository.
func NewOrderService(orderRepo *repository.OrderRepository, eventRepo *repository.EventRepository, credits *repository.CreditRepository) *OrderService {
	return &OrderService{
		OrderRepository: orderRepo,
		EventRepository: eventRepo,
		credits:         credits,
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
// The order does not read or spend the customer's credit.
func (s *OrderService) PlaceOrder(customerName string, order *models.Order, lines []models.OrderProduct) error {
	return s.PlaceRegisteredOrder(customerName, order, lines, RegisterPayment{})
}

// PlaceRegisteredOrder saves the order and, when asked, the change left as credit.
// Takeaway is written by the server onto the observation. Credit already on the customer stays untouched.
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
	creditMovement := s.changeLeftAsCredit(order, payment)
	if payment.LeaveChangeAsCredit && creditMovement == nil {
		return ErrChangeCreditWithoutChange
	}
	return s.CreateOrderWithLines(order, lines, creditMovement)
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
	if s.credits == nil || !payment.LeaveChangeAsCredit {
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
