package repository

import (
	"errors"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CreditRepository stores credit movements and the orders a use can pay.
type CreditRepository struct {
	db *gorm.DB
}

// NewCreditRepository builds a repository bound to db.
func NewCreditRepository(db *gorm.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

// Transaction runs fn inside a DB transaction (begin/commit or rollback on error).
func (r *CreditRepository) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}

// FindCustomerByIDTx loads one customer inside tx.
func (r *CreditRepository) FindCustomerByIDTx(tx *gorm.DB, customerID int) (*models.Customer, error) {
	customer := &models.Customer{}
	err := tx.First(customer, customerID).Error
	if err != nil {
		return nil, err
	}
	return customer, nil
}

// FindLatestOpenEventTx returns the newest open event. ErrRecordNotFound means the cash register is closed.
func (r *CreditRepository) FindLatestOpenEventTx(tx *gorm.DB) (*models.Event, error) {
	var event models.Event
	err := tx.Where("Open = ?", true).Order("created_at desc, id desc").First(&event).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

// CreateMovementTx inserts one grant or use inside tx.
func (r *CreditRepository) CreateMovementTx(tx *gorm.DB, movement *models.CustomerCreditMovement) error {
	return tx.Create(movement).Error
}

// ListMovementsByCustomerTx loads every movement of one customer inside tx.
func (r *CreditRepository) ListMovementsByCustomerTx(tx *gorm.DB, customerID int) (models.CustomerCreditMovements, error) {
	var movements models.CustomerCreditMovements
	err := tx.Where("customer_id = ?", customerID).Find(&movements).Error
	return movements, err
}

// FindCustomerWithOpenOrdersTx loads one customer and the unpaid orders, oldest first.
func (r *CreditRepository) FindCustomerWithOpenOrdersTx(tx *gorm.DB, customerID int) (*models.Customer, error) {
	customer := &models.Customer{}
	err := tx.
		Preload("Orders", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at asc, id asc").
				Where("CAST(paid_value AS REAL) < CAST(order_amount AS REAL)")
		}).
		Preload("Orders.Event").
		First(customer, customerID).Error
	if err != nil {
		return nil, err
	}
	return customer, nil
}

// UpdateOrderPaidValueTx persists paid_value for one order within tx.
func (r *CreditRepository) UpdateOrderPaidValueTx(tx *gorm.DB, orderID int, paidValue decimal.Decimal) error {
	return tx.Model(&models.Order{ID: orderID}).Update("paid_value", paidValue).Error
}

const creditBalanceSumSQL = `COALESCE(SUM(CASE direction
		WHEN 'grant' THEN ABS(CAST(amount AS REAL))
		WHEN 'use' THEN -ABS(CAST(amount AS REAL))
		ELSE 0 END), 0)`

const unusedBalancesSQL = `
SELECT
	customer_id,
	` + creditBalanceSumSQL + ` AS balance
FROM customer_credit_movements
WHERE customer_id IN ?
GROUP BY customer_id
`

const customerIDsWithPositiveBalanceSQL = `
SELECT customer_id
FROM (
	SELECT
		customer_id,
		` + creditBalanceSumSQL + ` AS balance
	FROM customer_credit_movements
	GROUP BY customer_id
) AS balances
WHERE CAST(balance AS REAL) > 0
`

type customerUnusedBalanceRow struct {
	CustomerID int             `gorm:"column:customer_id"`
	Balance    decimal.Decimal `gorm:"column:balance"`
}

// UnusedBalances returns the positive credit still available for each customer.
// Customers with no movements appear with zero without loading movement rows.
func (r *CreditRepository) UnusedBalances(customerIDs []int) (map[int]decimal.Decimal, error) {
	balances := make(map[int]decimal.Decimal, len(customerIDs))
	for _, customerID := range customerIDs {
		balances[customerID] = decimal.Zero
	}
	if len(customerIDs) == 0 {
		return balances, nil
	}
	var rows []customerUnusedBalanceRow
	err := r.db.Raw(unusedBalancesSQL, customerIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		balances[row.CustomerID] = row.Balance
	}
	return balances, nil
}

// UnusedBalance is the customer's advance that no order has used yet.
func (r *CreditRepository) UnusedBalance(customerID int) (decimal.Decimal, error) {
	balances, err := r.UnusedBalances([]int{customerID})
	if err != nil {
		return decimal.Zero, err
	}
	return balances[customerID], nil
}

// UnusedBalanceByName returns zero when the name is not a customer yet.
func (r *CreditRepository) UnusedBalanceByName(name string) (decimal.Decimal, error) {
	var customer models.Customer
	err := r.db.Where("name = ?", name).First(&customer).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return decimal.Zero, nil
	}
	if err != nil {
		return decimal.Zero, err
	}
	return r.UnusedBalance(customer.ID)
}

// ListCustomerIDsWithPositiveUnusedBalance returns customers who still have credit to spend.
func (r *CreditRepository) ListCustomerIDsWithPositiveUnusedBalance() ([]int, error) {
	var ids []int
	err := r.db.Raw(customerIDsWithPositiveBalanceSQL).Scan(&ids).Error
	return ids, err
}

// ListCustomerIDsWithGrant returns customers who received at least one credit.
func (r *CreditRepository) ListCustomerIDsWithGrant() ([]int, error) {
	var ids []int
	err := r.db.Model(&models.CustomerCreditMovement{}).
		Where("direction = ?", models.CreditDirectionGrant).
		Distinct("customer_id").
		Pluck("customer_id", &ids).Error
	return ids, err
}

// ListMovementsForCustomers loads the fields needed to build credit positions.
func (r *CreditRepository) ListMovementsForCustomers(customerIDs []int) (models.CustomerCreditMovements, error) {
	if len(customerIDs) == 0 {
		return models.CustomerCreditMovements{}, nil
	}
	var movements models.CustomerCreditMovements
	err := r.db.
		Select("customer_id", "direction", "amount", "order_id").
		Where("customer_id IN ?", customerIDs).
		Find(&movements).Error
	return movements, err
}

// ListCustomersByIDs loads the named customers.
func (r *CreditRepository) ListCustomersByIDs(customerIDs []int) ([]models.Customer, error) {
	if len(customerIDs) == 0 {
		return []models.Customer{}, nil
	}
	var customers []models.Customer
	err := r.db.Where("id IN ?", customerIDs).Find(&customers).Error
	return customers, err
}

// ListOrdersForCustomers loads orders with their events, oldest first.
func (r *CreditRepository) ListOrdersForCustomers(customerIDs []int) ([]models.Order, error) {
	if len(customerIDs) == 0 {
		return []models.Order{}, nil
	}
	var orders []models.Order
	err := r.db.
		Where("customer_id IN ?", customerIDs).
		Preload("Event").
		Order("created_at asc, id asc").
		Find(&orders).Error
	return orders, err
}
