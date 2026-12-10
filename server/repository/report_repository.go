package repository

import (
	"time"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// EventSummaryRow is one row from the event financial summaries report.
type EventSummaryRow struct {
	Id              int             `json:"event_id"`
	Name            string          `json:"event_name"`
	CreatedAt       time.Time       `json:"created_at"`
	OpenAmount      decimal.Decimal `json:"open_amount"`
	Incoming        decimal.Decimal `json:"incoming"`
	Outgoing        decimal.Decimal `json:"outgoing"`
	Debits      decimal.Decimal `json:"debits"`
	Balance     decimal.Decimal `json:"balance"`
	LiquidFunds     decimal.Decimal `json:"liquid_funds"`
}

// BalanceDayRow is one row from the balance-by-day report.
type BalanceDayRow struct {
	Date     string          `json:"date"`
	Incoming decimal.Decimal `json:"incoming"`
	Outgoing decimal.Decimal `json:"outgoing"`
}

// SoldProductReportRow is one sold line item in the sold-products report.
type SoldProductReportRow struct {
	EventName      string          `json:"event_name"`
	OrderCreatedAt time.Time       `json:"order_created_at"`
	CustomerName   string          `json:"customer_name"`
	ProductName    string          `json:"product_name"`
	Price          decimal.Decimal `json:"price"`
	Quantity       int             `json:"quantity"`
	Subtotal       decimal.Decimal `json:"subtotal"`
}

// ConsumptionReportRow is one row from the customer consumption report.
type ConsumptionReportRow struct {
	OrderDate       time.Time       `json:"order_date"`
	ConsumptionDate time.Time       `json:"consumption_date"`
	ProductName     string          `json:"product_name"`
	ProductPrice    decimal.Decimal `json:"product_price"`
	ProductQuantity int             `json:"product_quantity"`
}

// ReportRepository runs report queries against the database.
type ReportRepository struct {
	db *gorm.DB
}

// NewReportRepository builds a repository bound to db.
func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

const summariesSQL = `
select
	id,
	name,
	created_at,
	open_amount,
	incoming,
	outgoing,
	debits,
	0 as balance,
	0 as liquid_funds
from
	events
	left join (
		select
			sum(orders.order_amount) as incoming,
			event_id
		from
			orders
		group by
			event_id
	) as incomings
			on incomings.event_id = events.id
	left join (
		select
			sum(amount) as outgoing,
			event_id
		from
			outgoings
		group by
			event_id
	) as outgoings
		on outgoings.event_id = events.id
	left join (
			select
				sum(order_amount - paid_value) as debits,
				event_id
			from
				orders
			where
				CAST(paid_value AS REAL) < CAST(order_amount AS REAL)
			group by
				event_id
		) as debits
			on debits.event_id = events.id
order by created_at desc
`

const summariesCountSQL = `select count(*) from events`

const summariesLiquidFundsSQL = `
select coalesce(sum(coalesce(incomings.incoming, 0) - coalesce(outgoings.outgoing, 0)), 0) as total_liquid_funds
from events
left join (
	select sum(orders.order_amount) as incoming, event_id
	from orders
	group by event_id
) as incomings on incomings.event_id = events.id
left join (
	select sum(amount) as outgoing, event_id
	from outgoings
	group by event_id
) as outgoings on outgoings.event_id = events.id
`

const balanceSQL = `
select
	incoming.date as date,
	incoming,
	outgoing
from (
	select
		date(created_at, "localtime") as date,
		sum(order_amount) as incoming
	from
		orders
	group by date(created_at, "localtime")
) as incoming
left join (
	select
		date(created_at, "localtime") as date,
		sum(amount) as outgoing
	from
		outgoings
	group by
		date(created_at, "localtime")
	) as outgoings
		on incoming.date = outgoings.date
where
	incoming.date >= ?
	order by
	incoming.date desc

`

const balanceCountSQL = `
select count(*) from (
` + balanceSQL + `
) as balance_days
`

const soldProductsSQL = `
select
	e.name as event_name,
	o.created_at as order_created_at,
	c.name as customer_name,
	p.name as product_name,
	p.price as price,
	op.product_quantity as quantity,
	(p.price * op.product_quantity) as subtotal
from orders o
	join order_products op on o.id = op.order_id
	join products p on p.id = op.product_id
	join customers c on c.id = op.customer_id
	join events e on e.id = o.event_id
where o.event_id = ?
order by o.created_at desc
`

const soldProductsCountSQL = `
select count(*)
from orders o
	join order_products op on o.id = op.order_id
where o.event_id = ?
`

const soldProductsRevenueSQL = `
select coalesce(sum(order_amount), 0)
from orders
where event_id = ?
`

const consumptionSQL = `
select
	c.name as customer_name,
	o.created_at as order_date,
	o.updated_at as consumption_date,
	p.name as product_name,
	p.price as product_price,
	op.product_quantity as product_quantity
from
	orders o
	join order_products op
		on o.id = op.order_id
	join products p
		on p.id = op.product_id
	join customers c on c.id = op.customer_id
where
	c.id = ?
order by
	o.created_at desc

`

// ListEventSummaries runs the financial summary query for all events.
func (r *ReportRepository) ListEventSummaries() ([]EventSummaryRow, error) {
	var result []EventSummaryRow
	err := r.db.Raw(summariesSQL).Scan(&result).Error
	return result, err
}

// ListEventSummariesPage returns one page of event summaries.
func (r *ReportRepository) ListEventSummariesPage(offset, limit int) ([]EventSummaryRow, error) {
	var result []EventSummaryRow
	err := r.db.Raw(summariesSQL+" limit ? offset ?", limit, offset).Scan(&result).Error
	return result, err
}

// CountEventSummaries returns how many event summary rows exist.
func (r *ReportRepository) CountEventSummaries() (int64, error) {
	var count int64
	err := r.db.Raw(summariesCountSQL).Scan(&count).Error
	return count, err
}

// SumEventSummariesLiquidFunds returns incoming minus outgoing across all events.
func (r *ReportRepository) SumEventSummariesLiquidFunds() (decimal.Decimal, error) {
	var total decimal.Decimal
	err := r.db.Raw(summariesLiquidFundsSQL).Scan(&total).Error
	return total, err
}

// ListBalanceSinceDay runs the balance report for days on or after fromDate (YYYY-MM-DD).
func (r *ReportRepository) ListBalanceSinceDay(fromDate string) ([]BalanceDayRow, error) {
	var result []BalanceDayRow
	err := r.db.Raw(balanceSQL, fromDate).Scan(&result).Error
	return result, err
}

// ListBalanceSinceDayPage returns one page of balance-by-day rows.
func (r *ReportRepository) ListBalanceSinceDayPage(fromDate string, offset, limit int) ([]BalanceDayRow, error) {
	var result []BalanceDayRow
	err := r.db.Raw(balanceSQL+" limit ? offset ?", fromDate, limit, offset).Scan(&result).Error
	return result, err
}

// CountBalanceSinceDay returns how many balance rows exist for the period filter.
func (r *ReportRepository) CountBalanceSinceDay(fromDate string) (int64, error) {
	var count int64
	err := r.db.Raw(balanceCountSQL, fromDate).Scan(&count).Error
	return count, err
}

// ListConsumptionByCustomer returns all consumption (order line items) for a customer regardless of payment status.
func (r *ReportRepository) ListConsumptionByCustomer(customerID int) ([]ConsumptionReportRow, error) {
	var result []ConsumptionReportRow
	err := r.db.Raw(consumptionSQL, customerID).Scan(&result).Error
	return result, err
}

// ListConsumptionByCustomerPage returns one page of consumption rows for a customer.
func (r *ReportRepository) ListConsumptionByCustomerPage(customerID, offset, limit int) ([]ConsumptionReportRow, error) {
	var result []ConsumptionReportRow
	err := r.db.Raw(consumptionSQL+" limit ? offset ?", customerID, limit, offset).Scan(&result).Error
	return result, err
}

// CountConsumptionByCustomer returns how many consumption rows exist for a customer.
func (r *ReportRepository) CountConsumptionByCustomer(customerID int) (int64, error) {
	var count int64
	err := r.db.Raw(`
		select count(*)
		from orders o
			join order_products op on o.id = op.order_id
		where op.customer_id = ?
	`, customerID).Scan(&count).Error
	return count, err
}

// FindOutgoingsInDateRange loads outgoings in [from, toEnd) with Event preloaded.
func (r *ReportRepository) FindOutgoingsInDateRange(from, toEnd time.Time) ([]models.Outgoing, error) {
	var outgoings []models.Outgoing
	err := r.db.Where("created_at >= ? AND created_at < ?", from, toEnd).
		Preload("Event").
		Order("created_at").
		Find(&outgoings).Error
	return outgoings, err
}

func outgoingsInDateRangeQuery(db *gorm.DB, from, toEnd time.Time) *gorm.DB {
	return db.Model(&models.Outgoing{}).Where("created_at >= ? AND created_at < ?", from, toEnd)
}

// CountOutgoingsInDateRange counts outgoings in [from, toEnd).
func (r *ReportRepository) CountOutgoingsInDateRange(from, toEnd time.Time) (int64, error) {
	var count int64
	err := outgoingsInDateRangeQuery(r.db, from, toEnd).Count(&count).Error
	return count, err
}

// SumOutgoingAmountInDateRange sums outgoing amounts in [from, toEnd).
func (r *ReportRepository) SumOutgoingAmountInDateRange(from, toEnd time.Time) (decimal.Decimal, error) {
	var total decimal.Decimal
	err := outgoingsInDateRangeQuery(r.db, from, toEnd).Select("coalesce(sum(amount), 0)").Scan(&total).Error
	return total, err
}

// FindOutgoingsInDateRangePage loads one page of outgoings in [from, toEnd) with Event preloaded.
func (r *ReportRepository) FindOutgoingsInDateRangePage(from, toEnd time.Time, offset, limit int) ([]models.Outgoing, error) {
	var outgoings []models.Outgoing
	err := outgoingsInDateRangeQuery(r.db, from, toEnd).
		Preload("Event").
		Order("created_at").
		Offset(offset).
		Limit(limit).
		Find(&outgoings).Error
	return outgoings, err
}

// ListSoldProductsByEventPage returns one page of sold product rows for an event.
func (r *ReportRepository) ListSoldProductsByEventPage(eventID, offset, limit int) ([]SoldProductReportRow, error) {
	var result []SoldProductReportRow
	err := r.db.Raw(soldProductsSQL+" limit ? offset ?", eventID, limit, offset).Scan(&result).Error
	return result, err
}

// CountSoldProductsByEvent counts sold product line items for an event.
func (r *ReportRepository) CountSoldProductsByEvent(eventID int) (int64, error) {
	var count int64
	err := r.db.Raw(soldProductsCountSQL, eventID).Scan(&count).Error
	return count, err
}

// SumSoldProductsRevenueByEvent returns total order_amount for an event.
func (r *ReportRepository) SumSoldProductsRevenueByEvent(eventID int) (decimal.Decimal, error) {
	var total decimal.Decimal
	err := r.db.Raw(soldProductsRevenueSQL, eventID).Scan(&total).Error
	return total, err
}
