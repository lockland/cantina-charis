package models

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	// CreditDirectionGrant is troco left as credit on a cash order (amount stored negative).
	CreditDirectionGrant = "grant"
	// CreditDirectionUse is part of the balance applied to one order.
	CreditDirectionUse = "use"
)

// CustomerCreditMovement is one fact about a customer's credit balance.
// The balance is the sum of these rows. It is not stored on Customer:
// customers.debit_value was removed so a balance lives in the facts that produced it.
type CustomerCreditMovement struct {
	ID         int  `json:"id" gorm:"primaryKey"`
	CustomerID int  `json:"customer_id" gorm:"index;not null"`
	EventID    int  `json:"event_id" gorm:"index;not null"`
	OrderID    *int `json:"order_id" gorm:"index"`
	// Amount for a grant is negative: troco the house keeps for the customer.
	Amount    decimal.Decimal `json:"amount" gorm:"type:numeric;not null"`
	Direction string          `json:"direction" gorm:"not null"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// TableName keeps the report SQL and the model on the same table.
func (CustomerCreditMovement) TableName() string {
	return "customer_credit_movements"
}

// CustomerCreditMovements is a named slice so the balance can live next to the rows.
type CustomerCreditMovements []CustomerCreditMovement

// UnusedBalance is the positive credit the customer can still use.
// Grants add the absolute amount; uses subtract it.
func (m CustomerCreditMovements) UnusedBalance() decimal.Decimal {
	balance := decimal.Zero
	for i := range m {
		switch m[i].Direction {
		case CreditDirectionGrant:
			balance = balance.Add(m[i].Amount.Abs())
		case CreditDirectionUse:
			balance = balance.Sub(m[i].Amount.Abs())
		}
	}
	return balance
}

// ByCustomer groups movements by customer_id.
func (m CustomerCreditMovements) ByCustomer() map[int]CustomerCreditMovements {
	grouped := make(map[int]CustomerCreditMovements)
	for i := range m {
		customerID := m[i].CustomerID
		grouped[customerID] = append(grouped[customerID], m[i])
	}
	return grouped
}
