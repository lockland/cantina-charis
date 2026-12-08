import { useCallback, useEffect, useState } from "react"
import { getOutgoingsByDateRange } from "../../../hooks/useAPI"
import DecimalFormatter from "../../../helpers/Decimal"
import { moneyAmount } from "../../../helpers/money"
import { DEFAULT_REPORT_PAGE_SIZE, type OutgoingsReportPage } from "../../../types/reportPagination"
import { OutgoingRow, type OutgoingReportItem } from "./outgoingsReport"
import ReportOutgoingsTab from "./ReportOutgoingsTab"
import { ReportPageFrame } from "./ReportPageFrame"

function formatDateForApi(d: Date): string {
  return d.toISOString().slice(0, 10)
}

function mapOutgoingItems(items: OutgoingReportItem[]): OutgoingRow[] {
  return items.map((item) => ({
    event_name: item.event_name,
    created_at: item.created_at,
    description: item.description ?? "",
    amount: moneyAmount(item.amount),
  }))
}

export default function ReportOutgoingsPage() {
  const [dateRange, setDateRange] = useState<[Date | null, Date | null]>([null, null])
  const [outgoingsRows, setOutgoingsRows] = useState<OutgoingRow[]>([])
  const [outgoingsTotal, setOutgoingsTotal] = useState<string>("R$ 0,00")
  const [totalCount, setTotalCount] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_REPORT_PAGE_SIZE)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const fetchOutgoings = useCallback(async (from: Date, to: Date, activePage: number, activePageSize: number) => {
    setLoading(true)
    setError(null)
    try {
      const fromStr = formatDateForApi(from)
      const toStr = formatDateForApi(to)
      const response = (await getOutgoingsByDateRange(fromStr, toStr, activePage, activePageSize)) as OutgoingsReportPage
      const items = Array.isArray(response.items) ? (response.items as OutgoingReportItem[]) : []
      setOutgoingsRows(mapOutgoingItems(items))
      setOutgoingsTotal(DecimalFormatter.format(moneyAmount(response.total_amount)))
      setTotalCount(Number(response.total_count) || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar despesas")
      setOutgoingsRows([])
      setOutgoingsTotal(DecimalFormatter.format(0))
      setTotalCount(0)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const [from, to] = dateRange
    if (from && to) {
      fetchOutgoings(from, to, page, pageSize)
    } else {
      setOutgoingsRows([])
      setOutgoingsTotal(DecimalFormatter.format(0))
      setTotalCount(0)
    }
  }, [dateRange, fetchOutgoings, page, pageSize])

  function handleDateRangeChange(value: [Date | null, Date | null]) {
    setDateRange(value)
    setPage(1)
  }

  function handlePageSizeChange(nextPageSize: number) {
    setPageSize(nextPageSize)
    setPage(1)
  }

  return (
    <ReportPageFrame loading={loading} error={error} keepContent>
      <ReportOutgoingsTab
        dateRange={dateRange}
        onDateRangeChange={handleDateRangeChange}
        outgoingsRows={outgoingsRows}
        outgoingsTotal={outgoingsTotal}
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        onPageChange={setPage}
        onPageSizeChange={handlePageSizeChange}
      />
    </ReportPageFrame>
  )
}