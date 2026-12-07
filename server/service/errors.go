package service

import "errors"

var (
	// ErrDebitCustomerNotFound is returned when no customer row exists for the id.
	ErrDebitCustomerNotFound = errors.New("customer not found")
	// ErrDebitNoOutstandingWithPayment is returned when payment is positive but the customer has no open orders.
	ErrDebitNoOutstandingWithPayment = errors.New("no outstanding orders for this customer")
	// ErrOrderAlreadyFullyPaid is returned when a full payment is requested but paid_value already covers order_amount.
	ErrOrderAlreadyFullyPaid = errors.New("order already fully paid")
	// ErrEventClosed is returned when trying to create a record on a closed event.
	ErrEventClosed = errors.New("event is closed")
	// ErrCreditCustomerNotFound is returned when no customer row exists for the credit.
	ErrCreditCustomerNotFound = errors.New("customer not found")
	// ErrCreditAmountNotPositive is returned when a grant or a use is zero or negative.
	ErrCreditAmountNotPositive = errors.New("credit amount must be positive")
	// ErrCreditInsufficient is returned when the requested use is larger than the unused balance.
	ErrCreditInsufficient = errors.New("credit balance is not enough")
	// ErrCreditNoOutstanding is returned when a use is requested and the customer has no open orders.
	ErrCreditNoOutstanding = errors.New("no outstanding orders for this customer")
	// ErrInvalidPrintRequest is returned when the ticket, the printer, or the layout settings cannot be printed.
	ErrInvalidPrintRequest = errors.New("invalid print request")
)
