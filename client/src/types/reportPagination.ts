export interface PaginatedReport<T> {
  items: T[]
  page: number
  page_size: number
  total_count: number
}

export interface EventsSummaryReportPage extends PaginatedReport<unknown> {
  total_liquid_funds: unknown
}

export interface OutgoingsReportPage extends PaginatedReport<unknown> {
  total_amount: unknown
}

export interface SoldProductsReportPage extends PaginatedReport<unknown> {
  total_revenue: unknown
}

export const DEFAULT_REPORT_PAGE_SIZE = 10
export const MAX_REPORT_PAGE_SIZE = 100
export const REPORT_PAGE_SIZE_OPTIONS = ["10", "25", "50", "100"]

export function buildReportPageQuery(page: number, pageSize: number): string {
  const query = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
  })
  return query.toString()
}