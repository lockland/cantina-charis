import { useCallback, useEffect, useState } from "react"
import { getAllEvents, getSoldProductsReport } from "../../../hooks/useAPI"
import type { EventType } from "../../../models/Event"
import DecimalFormatter from "../../../helpers/Decimal"
import { moneyAmount } from "../../../helpers/money"
import { DEFAULT_REPORT_PAGE_SIZE, type SoldProductsReportPage } from "../../../types/reportPagination"
import { SoldProductRow, mapSoldProductRowFromApi } from "./soldProductsReport"
import ReportSoldProductsTab from "./ReportSoldProductsTab"
import { ReportPageFrame } from "./ReportPageFrame"

export default function ReportSoldProductsPage() {
  const [eventOptions, setEventOptions] = useState<{ value: string; label: string }[]>([])
  const [selectedEventId, setSelectedEventId] = useState<string | null>(null)
  const [soldProductsRows, setSoldProductsRows] = useState<SoldProductRow[]>([])
  const [soldProductsTotal, setSoldProductsTotal] = useState<string>("R$ 0,00")
  const [totalCount, setTotalCount] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_REPORT_PAGE_SIZE)
  const [loadingEvents, setLoadingEvents] = useState(true)
  const [loadingProducts, setLoadingProducts] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    setLoadingEvents(true)
    setError(null)
    getAllEvents()
      .then((response: EventType[]) => {
        setEventOptions(response.map((event) => ({ value: String(event.event_id), label: event.event_name })))
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Erro ao carregar"))
      .finally(() => setLoadingEvents(false))
  }, [])

  const loadSoldProducts = useCallback(async (eventId: string, activePage: number, activePageSize: number) => {
    setLoadingProducts(true)
    setError(null)
    try {
      const response = (await getSoldProductsReport(Number(eventId), activePage, activePageSize)) as SoldProductsReportPage
      const items = Array.isArray(response.items) ? (response.items as SoldProductRow[]) : []
      setSoldProductsRows(items.map(mapSoldProductRowFromApi))
      setSoldProductsTotal(DecimalFormatter.format(moneyAmount(response.total_revenue)))
      setTotalCount(Number(response.total_count) || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar produtos vendidos")
      setSoldProductsRows([])
      setSoldProductsTotal(DecimalFormatter.format(0))
      setTotalCount(0)
    } finally {
      setLoadingProducts(false)
    }
  }, [])

  useEffect(() => {
    if (!selectedEventId) {
      setSoldProductsRows([])
      setSoldProductsTotal(DecimalFormatter.format(0))
      setTotalCount(0)
      return
    }
    loadSoldProducts(selectedEventId, page, pageSize)
  }, [selectedEventId, page, pageSize, loadSoldProducts])

  function handleEventSelect(eventId: string | null) {
    setSelectedEventId(eventId)
    setPage(1)
  }

  function handlePageSizeChange(nextPageSize: number) {
    setPageSize(nextPageSize)
    setPage(1)
  }

  const loading = loadingEvents || loadingProducts

  return (
    <ReportPageFrame loading={loading} error={error} keepContent>
      <ReportSoldProductsTab
        eventOptions={eventOptions}
        selectedEventId={selectedEventId}
        soldProductsRows={soldProductsRows}
        soldProductsTotal={soldProductsTotal}
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        onEventSelect={handleEventSelect}
        onPageChange={setPage}
        onPageSizeChange={handlePageSizeChange}
      />
    </ReportPageFrame>
  )
}