package repository

import (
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

// ListCustomerIDsWithGrant returns customers who received at least one credit.
func (r *CreditRepository) ListCustomerIDsWithGrant() ([]int, error) {
	var ids []int
	err := r.db.Model(&models.CustomerCreditMovement{}).
		Where("direction = ?", models.CreditDirectionGrant).
		Distinct("customer_id").
		Pluck("customer_id", &ids).Error
	return ids, err
}

// ListMovementsForCustomers loads movements for the given customers.
func (r *CreditRepository) ListMovementsForCustomers(customerIDs []int) (models.CustomerCreditMovements, error) {
	if len(customerIDs) == 0 {
		return models.CustomerCreditMovements{}, nil
	}
	var movements models.CustomerCreditMovements
	err := r.db.Where("customer_id IN ?", customerIDs).Find(&movements).Error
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
