package repository

import (
	"errors"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CreditRepository reads and updates customer credit_balance.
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

// UnusedBalances returns credit_balance for each customer id. Missing ids stay at zero.
func (r *CreditRepository) UnusedBalances(customerIDs []int) (map[int]decimal.Decimal, error) {
	balances := make(map[int]decimal.Decimal, len(customerIDs))
	for _, customerID := range customerIDs {
		balances[customerID] = decimal.Zero
	}
	if len(customerIDs) == 0 {
		return balances, nil
	}
	var customers []models.Customer
	err := r.db.Model(&models.Customer{}).
		Select("id", "credit_balance").
		Where("id IN ?", customerIDs).
		Find(&customers).Error
	if err != nil {
		return nil, err
	}
	for _, customer := range customers {
		balances[customer.ID] = customer.CreditBalance
	}
	return balances, nil
}

// UnusedBalance reads credit_balance for one customer.
func (r *CreditRepository) UnusedBalance(customerID int) (decimal.Decimal, error) {
	balances, err := r.UnusedBalances([]int{customerID})
	if err != nil {
		return decimal.Zero, err
	}
	return balances[customerID], nil
}

// UnusedBalanceTx reads credit_balance inside tx.
func (r *CreditRepository) UnusedBalanceTx(tx *gorm.DB, customerID int) (decimal.Decimal, error) {
	var customer models.Customer
	err := tx.Select("credit_balance").First(&customer, customerID).Error
	if err != nil {
		return decimal.Zero, err
	}
	return customer.CreditBalance, nil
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
	return customer.CreditBalance, nil
}

// ListCustomerIDsWithPositiveUnusedBalance returns customers with credit_balance > 0.
func (r *CreditRepository) ListCustomerIDsWithPositiveUnusedBalance() ([]int, error) {
	var ids []int
	err := r.db.Model(&models.Customer{}).
		Where("CAST(credit_balance AS REAL) > 0").
		Pluck("id", &ids).Error
	return ids, err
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

// AddCreditBalanceTx increases credit_balance inside tx.
func (r *CreditRepository) AddCreditBalanceTx(tx *gorm.DB, customerID int, amount decimal.Decimal) error {
	if !amount.GreaterThan(decimal.Zero) {
		return nil
	}
	current, err := r.UnusedBalanceTx(tx, customerID)
	if err != nil {
		return err
	}
	next := current.Add(amount)
	return tx.Model(&models.Customer{ID: customerID}).Update("credit_balance", next).Error
}

var ErrInsufficientCreditBalance = errors.New("insufficient credit balance")

// ZeroCreditBalanceTx sets credit_balance to zero for one customer.
func (r *CreditRepository) ZeroCreditBalanceTx(tx *gorm.DB, customerID int) error {
	return tx.Model(&models.Customer{ID: customerID}).Update("credit_balance", decimal.Zero).Error
}

// DeductCreditBalanceTx decreases credit_balance when there is enough left.
func (r *CreditRepository) DeductCreditBalanceTx(tx *gorm.DB, customerID int, amount decimal.Decimal) error {
	if !amount.GreaterThan(decimal.Zero) {
		return nil
	}
	result := tx.Model(&models.Customer{}).
		Where("id = ? AND CAST(credit_balance AS REAL) >= CAST(? AS REAL)", customerID, amount).
		Update("credit_balance", gorm.Expr("CAST(credit_balance AS REAL) - ?", amount))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrInsufficientCreditBalance
	}
	return nil
}
