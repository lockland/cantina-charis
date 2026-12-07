package models

import (
	"time"

	"github.com/shopspring/decimal"
)

const (
	// CreditDirectionGrant is money the customer handed to the cash register before a sale.
	CreditDirectionGrant = "grant"
	// CreditDirectionUse is part of that money applied to one order.
	CreditDirectionUse = "use"
)

// CustomerCreditMovement is one fact about a customer's advance.
// The balance is the sum of these rows. It is not stored on Customer:
// customers.debit_value was removed so a balance lives in the facts that produced it.
type CustomerCreditMovement struct {
	ID         int             `json:"id" gorm:"primaryKey"`
	CustomerID int             `json:"customer_id" gorm:"index;not null"`
	EventID    int             `json:"event_id" gorm:"index;not null"`
	OrderID    *int            `json:"order_id" gorm:"index"`
	Amount     decimal.Decimal `json:"amount" gorm:"type:numeric;not null"`
	Direction  string          `json:"direction" gorm:"not null"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// TableName keeps the report SQL and the model on the same table.
func (CustomerCreditMovement) TableName() string {
	return "customer_credit_movements"
}

// CustomerCreditMovements is a named slice so the balance can live next to the rows.
type CustomerCreditMovements []CustomerCreditMovement

// UnusedBalance is grants minus uses. A direction the ledger does not know is ignored.
func (m CustomerCreditMovements) UnusedBalance() decimal.Decimal {
	balance := decimal.Zero
	for i := range m {
		switch m[i].Direction {
		case CreditDirectionGrant:
			balance = balance.Add(m[i].Amount)
		case CreditDirectionUse:
			balance = balance.Sub(m[i].Amount)
		}
	}
	return balance
}
