import { useCallback, useEffect, useState } from "react"
import { getEventsSummary } from "../../../hooks/useAPI"
import DecimalFormatter from "../../../helpers/Decimal"
import { moneyAmount } from "../../../helpers/money"
import ReportEntry, { type ReportEntryData } from "../../../models/ReportEntry"
import { DEFAULT_REPORT_PAGE_SIZE, type EventsSummaryReportPage } from "../../../types/reportPagination"
import ReportSummariesTab from "./ReportSummariesTab"
import { ReportPageFrame } from "./ReportPageFrame"

export default function ReportSummaryPage() {
  const [summaryRows, setSummaryRows] = useState<ReportEntry[]>([])
  const [totalLiquidFundsLabel, setTotalLiquidFundsLabel] = useState(DecimalFormatter.format(0))
  const [totalCount, setTotalCount] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_REPORT_PAGE_SIZE)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const loadSummaries = useCallback(async (activePage: number, activePageSize: number) => {
    setLoading(true)
    setError(null)
    try {
      const response = (await getEventsSummary(activePage, activePageSize)) as EventsSummaryReportPage
      const items = Array.isArray(response.items) ? response.items : []
      setSummaryRows(items.map((entryData) => ReportEntry.buildFromData(entryData as ReportEntryData)))
      setTotalLiquidFundsLabel(DecimalFormatter.format(moneyAmount(response.total_liquid_funds)))
      setTotalCount(Number(response.total_count) || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar")
      setSummaryRows([])
      setTotalCount(0)
      setTotalLiquidFundsLabel(DecimalFormatter.format(0))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadSummaries(page, pageSize)
  }, [loadSummaries, page, pageSize])

  function handlePageSizeChange(nextPageSize: number) {
    setPageSize(nextPageSize)
    setPage(1)
  }

  return (
    <ReportPageFrame loading={loading} error={error} keepContent>
      <ReportSummariesTab
        summaryRows={summaryRows}
        totalLiquidFundsLabel={totalLiquidFundsLabel}
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        onPageChange={setPage}
        onPageSizeChange={handlePageSizeChange}
      />
    </ReportPageFrame>
  )
}