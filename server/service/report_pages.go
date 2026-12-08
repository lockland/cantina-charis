package service

import (
	"time"

	"github.com/lockland/cantina-charis/server/models"
	"github.com/lockland/cantina-charis/server/pagination"
	"github.com/lockland/cantina-charis/server/repository"
	"github.com/shopspring/decimal"
)

// EventSummariesPage is the paginated event summaries report payload.
type EventSummariesPage struct {
	pagination.PageResult[repository.EventSummaryRow]
	TotalLiquidFunds decimal.Decimal `json:"total_liquid_funds"`
}

// BalanceReportPage is the paginated balance-by-day report payload.
type BalanceReportPage struct {
	pagination.PageResult[repository.BalanceDayRow]
}

// ConsumptionReportPage is the paginated customer consumption report payload.
type ConsumptionReportPage struct {
	pagination.PageResult[repository.ConsumptionReportRow]
}

// OutgoingsReportPage is the paginated outgoings report payload.
type OutgoingsReportPage struct {
	pagination.PageResult[models.OutgoingReportRow]
	TotalAmount decimal.Decimal `json:"total_amount"`
}

// SoldProductsReportPage is the paginated sold-products report payload.
type SoldProductsReportPage struct {
	pagination.PageResult[repository.SoldProductReportRow]
	TotalRevenue decimal.Decimal `json:"total_revenue"`
}

func applyEventSummaryBalances(rows []repository.EventSummaryRow) {
	for i := range rows {
		rows[i].Balance = rows[i].OpenAmount.Add(rows[i].Incoming).Sub(rows[i].Outgoing)
		rows[i].LiquidFunds = rows[i].Incoming.Sub(rows[i].Outgoing)
	}
}

// ListEventSummariesPage returns a page of summaries and the total liquid funds for all events.
func (s *ReportService) ListEventSummariesPage(params pagination.Params) (EventSummariesPage, error) {
	totalLiquidFunds, err := s.ReportRepository.SumEventSummariesLiquidFunds()
	if err != nil {
		return EventSummariesPage{}, err
	}
	totalCount, err := s.ReportRepository.CountEventSummaries()
	if err != nil {
		return EventSummariesPage{}, err
	}
	rows, err := s.ReportRepository.ListEventSummariesPage(params.Offset, params.PageSize)
	if err != nil {
		return EventSummariesPage{}, err
	}
	applyEventSummaryBalances(rows)
	return EventSummariesPage{
		PageResult:       pagination.NewPageResult(rows, params, totalCount),
		TotalLiquidFunds: totalLiquidFunds,
	}, nil
}

// ListBalanceSinceDayPage returns a paginated balance report.
func (s *ReportService) ListBalanceSinceDayPage(fromDate string, params pagination.Params) (BalanceReportPage, error) {
	totalCount, err := s.ReportRepository.CountBalanceSinceDay(fromDate)
	if err != nil {
		return BalanceReportPage{}, err
	}
	rows, err := s.ReportRepository.ListBalanceSinceDayPage(fromDate, params.Offset, params.PageSize)
	if err != nil {
		return BalanceReportPage{}, err
	}
	return BalanceReportPage{
		PageResult: pagination.NewPageResult(rows, params, totalCount),
	}, nil
}

// ListConsumptionByCustomerPage returns a paginated consumption report for one customer.
func (s *ReportService) ListConsumptionByCustomerPage(customerID int, params pagination.Params) (ConsumptionReportPage, error) {
	totalCount, err := s.ReportRepository.CountConsumptionByCustomer(customerID)
	if err != nil {
		return ConsumptionReportPage{}, err
	}
	rows, err := s.ReportRepository.ListConsumptionByCustomerPage(customerID, params.Offset, params.PageSize)
	if err != nil {
		return ConsumptionReportPage{}, err
	}
	return ConsumptionReportPage{
		PageResult: pagination.NewPageResult(rows, params, totalCount),
	}, nil
}

// OutgoingReportRowsInRangePage returns one page of outgoings and the total amount in the range.
func (s *ReportService) OutgoingReportRowsInRangePage(from, toEnd time.Time, params pagination.Params) (OutgoingsReportPage, error) {
	totalAmount, err := s.ReportRepository.SumOutgoingAmountInDateRange(from, toEnd)
	if err != nil {
		return OutgoingsReportPage{}, err
	}
	totalCount, err := s.ReportRepository.CountOutgoingsInDateRange(from, toEnd)
	if err != nil {
		return OutgoingsReportPage{}, err
	}
	outgoings, err := s.ReportRepository.FindOutgoingsInDateRangePage(from, toEnd, params.Offset, params.PageSize)
	if err != nil {
		return OutgoingsReportPage{}, err
	}
	rows := make([]models.OutgoingReportRow, 0, len(outgoings))
	for i := range outgoings {
		rows = append(rows, outgoings[i].ReportRow())
	}
	return OutgoingsReportPage{
		PageResult:  pagination.NewPageResult(rows, params, totalCount),
		TotalAmount: totalAmount,
	}, nil
}

// ListSoldProductsByEventPage returns one page of sold products and total event revenue.
func (s *ReportService) ListSoldProductsByEventPage(eventID int, params pagination.Params) (SoldProductsReportPage, error) {
	totalRevenue, err := s.ReportRepository.SumSoldProductsRevenueByEvent(eventID)
	if err != nil {
		return SoldProductsReportPage{}, err
	}
	totalCount, err := s.ReportRepository.CountSoldProductsByEvent(eventID)
	if err != nil {
		return SoldProductsReportPage{}, err
	}
	rows, err := s.ReportRepository.ListSoldProductsByEventPage(eventID, params.Offset, params.PageSize)
	if err != nil {
		return SoldProductsReportPage{}, err
	}
	return SoldProductsReportPage{
		PageResult:   pagination.NewPageResult(rows, params, totalCount),
		TotalRevenue: totalRevenue,
	}, nil
}