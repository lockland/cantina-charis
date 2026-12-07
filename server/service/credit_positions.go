package service

import (
	"sort"
	"time"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
)

// CreditCustomerRef is the customer shown on the credit screen.
type CreditCustomerRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// UnusedCreditRow is a customer who still has advance money that no order has used.
type UnusedCreditRow struct {
	Customer     CreditCustomerRef `json:"customer"`
	UnusedCredit decimal.Decimal   `json:"unused_credit"`
}

// ConsumedPaidCreditRow is an order settled with at least some of the customer's credit.
type ConsumedPaidCreditRow struct {
	Customer     CreditCustomerRef `json:"customer"`
	OrderID      int               `json:"order_id"`
	EventName    string            `json:"event_name"`
	OrderAmount  decimal.Decimal   `json:"order_amount"`
	PaidByCredit decimal.Decimal   `json:"paid_by_credit"`
	PaidValue    decimal.Decimal   `json:"paid_value"`
}

// ConsumedUnpaidOrderRow is one open order on the credit screen.
type ConsumedUnpaidOrderRow struct {
	OrderID     int             `json:"order_id"`
	EventName   string          `json:"event_name"`
	OrderDate   time.Time       `json:"order_date"`
	OrderAmount decimal.Decimal `json:"order_amount"`
	PaidValue   decimal.Decimal `json:"paid_value"`
}

// ConsumedUnpaidCreditRow is a customer who received credit and still owes at least one order.
type ConsumedUnpaidCreditRow struct {
	Customer     CreditCustomerRef        `json:"customer"`
	UnusedCredit decimal.Decimal          `json:"unused_credit"`
	Orders       []ConsumedUnpaidOrderRow `json:"orders"`
}

// CreditLists is the three readings the credit screen draws. Empty slices stay empty in JSON.
type CreditLists struct {
	Unused         []UnusedCreditRow         `json:"unused"`
	ConsumedPaid   []ConsumedPaidCreditRow   `json:"consumed_paid"`
	ConsumedUnpaid []ConsumedUnpaidCreditRow `json:"consumed_unpaid"`
}

func emptyCreditLists() CreditLists {
	return CreditLists{
		Unused:         []UnusedCreditRow{},
		ConsumedPaid:   []ConsumedPaidCreditRow{},
		ConsumedUnpaid: []ConsumedUnpaidCreditRow{},
	}
}

func buildCreditLists(customers []models.Customer, movements models.CustomerCreditMovements, orders []models.Order) CreditLists {
	lists := emptyCreditLists()
	byCustomer := map[int]models.CustomerCreditMovements{}
	paidByCredit := map[int]decimal.Decimal{}
	for i := range movements {
		movement := movements[i]
		byCustomer[movement.CustomerID] = append(byCustomer[movement.CustomerID], movement)
		if movement.Direction != models.CreditDirectionUse || movement.OrderID == nil {
			continue
		}
		paidByCredit[*movement.OrderID] = paidByCredit[*movement.OrderID].Add(movement.Amount)
	}

	ordersByCustomer := map[int][]models.Order{}
	for i := range orders {
		order := orders[i]
		ordersByCustomer[order.CustomerID] = append(ordersByCustomer[order.CustomerID], order)
	}

	for i := range customers {
		customer := customers[i]
		ref := CreditCustomerRef{ID: customer.ID, Name: customer.Name}
		balance := byCustomer[customer.ID].UnusedBalance()
		if balance.GreaterThan(decimal.Zero) {
			lists.Unused = append(lists.Unused, UnusedCreditRow{
				Customer:     ref,
				UnusedCredit: balance,
			})
		}
		openOrders := []ConsumedUnpaidOrderRow{}
		for _, order := range ordersByCustomer[customer.ID] {
			creditPaid := paidByCredit[order.ID]
			if order.Residual().IsZero() && creditPaid.GreaterThan(decimal.Zero) {
				lists.ConsumedPaid = append(lists.ConsumedPaid, ConsumedPaidCreditRow{
					Customer:     ref,
					OrderID:      order.ID,
					EventName:    order.Event.Name,
					OrderAmount:  order.OrderAmount,
					PaidByCredit: creditPaid,
					PaidValue:    order.PaidValue,
				})
				continue
			}
			if order.Residual().GreaterThan(decimal.Zero) {
				openOrders = append(openOrders, ConsumedUnpaidOrderRow{
					OrderID:     order.ID,
					EventName:   order.Event.Name,
					OrderDate:   creditOrderDate(order),
					OrderAmount: order.OrderAmount,
					PaidValue:   order.PaidValue,
				})
			}
		}
		if len(openOrders) > 0 {
			lists.ConsumedUnpaid = append(lists.ConsumedUnpaid, ConsumedUnpaidCreditRow{
				Customer:     ref,
				UnusedCredit: balance,
				Orders:       openOrders,
			})
		}
	}

	sort.Slice(lists.Unused, func(i, j int) bool {
		return lists.Unused[i].Customer.Name < lists.Unused[j].Customer.Name
	})
	sort.Slice(lists.ConsumedPaid, func(i, j int) bool {
		if lists.ConsumedPaid[i].Customer.Name == lists.ConsumedPaid[j].Customer.Name {
			return lists.ConsumedPaid[i].OrderID < lists.ConsumedPaid[j].OrderID
		}
		return lists.ConsumedPaid[i].Customer.Name < lists.ConsumedPaid[j].Customer.Name
	})
	sort.Slice(lists.ConsumedUnpaid, func(i, j int) bool {
		return lists.ConsumedUnpaid[i].Customer.Name < lists.ConsumedUnpaid[j].Customer.Name
	})
	return lists
}

func creditOrderDate(order models.Order) time.Time {
	if order.CreatedAt.Before(order.Event.CreatedAt) {
		return order.Event.CreatedAt
	}
	return order.CreatedAt
}
