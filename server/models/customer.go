package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type Customer struct {
	ID            int             `json:"customer_id"`
	Name          string          `json:"customer_name" gorm:"uniqueIndex"`
	CreditBalance decimal.Decimal `json:"credit_balance" gorm:"type:numeric;default:0.00"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
	Orders        Orders          `json:"orders"`
}