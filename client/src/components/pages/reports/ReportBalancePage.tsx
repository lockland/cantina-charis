import { useCallback, useEffect, useState } from "react"
import { getBalance } from "../../../hooks/useAPI"
import DailyBalanceEntry from "../../../models/DailyBalance"
import { DEFAULT_REPORT_PAGE_SIZE, type PaginatedReport } from "../../../types/reportPagination"
import ReportBalanceTab from "./ReportBalanceTab"
import { ReportPageFrame } from "./ReportPageFrame"

const BALANCE_DAYS = 7

export default function ReportBalancePage() {
  const [balance, setBalance] = useState<DailyBalanceEntry[]>([])
  const [totalCount, setTotalCount] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_REPORT_PAGE_SIZE)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const loadBalance = useCallback(async (activePage: number, activePageSize: number) => {
    setLoading(true)
    setError(null)
    try {
      const response = (await getBalance(BALANCE_DAYS, activePage, activePageSize)) as PaginatedReport<unknown>
      const items = Array.isArray(response.items) ? response.items : []
      setBalance(
        items.map((entryData) =>
          DailyBalanceEntry.buildFromData(entryData as Parameters<typeof DailyBalanceEntry.buildFromData>[0])
        )
      )
      setTotalCount(Number(response.total_count) || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar")
      setBalance([])
      setTotalCount(0)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadBalance(page, pageSize)
  }, [loadBalance, page, pageSize])

  function handlePageSizeChange(nextPageSize: number) {
    setPageSize(nextPageSize)
    setPage(1)
  }

  return (
    <ReportPageFrame loading={loading} error={error} keepContent>
      <ReportBalanceTab
        balance={balance}
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        onPageChange={setPage}
        onPageSizeChange={handlePageSizeChange}
      />
    </ReportPageFrame>
  )
}