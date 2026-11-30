import { useCallback, useEffect, useState } from "react"
import { getOutgoingsByDateRange } from "../../../hooks/useAPI"
import DecimalFormatter from "../../../helpers/Decimal"
import { OutgoingRow, buildOutgoingsRowsFromReport, type OutgoingReportItem } from "./outgoingsReport"
import ReportOutgoingsTab from "./ReportOutgoingsTab"
import { ReportPageFrame } from "./ReportPageFrame"

function formatDateForApi(d: Date): string {
  return d.toISOString().slice(0, 10)
}

export default function ReportOutgoingsPage() {
  const [dateRange, setDateRange] = useState<[Date | null, Date | null]>([null, null])
  const [outgoingsRows, setOutgoingsRows] = useState<OutgoingRow[]>([])
  const [outgoingsTotal, setOutgoingsTotal] = useState<string>("R$ 0,00")
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const fetchOutgoings = useCallback(async (from: Date, to: Date) => {
    setLoading(true)
    setError(null)
    try {
      const fromStr = formatDateForApi(from)
      const toStr = formatDateForApi(to)
      const items: unknown = await getOutgoingsByDateRange(fromStr, toStr)
      const rowsSource: OutgoingReportItem[] = Array.isArray(items) ? items as OutgoingReportItem[] : []
      const { rows, total } = buildOutgoingsRowsFromReport(rowsSource)
      setOutgoingsRows(rows)
      setOutgoingsTotal(DecimalFormatter.format(total))
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar despesas")
      setOutgoingsRows([])
      setOutgoingsTotal(DecimalFormatter.format(0))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    const [from, to] = dateRange
    if (from && to) {
      fetchOutgoings(from, to)
    } else {
      setOutgoingsRows([])
      setOutgoingsTotal(DecimalFormatter.format(0))
    }
  }, [dateRange, fetchOutgoings])

  return (
    <ReportPageFrame loading={loading} error={error} keepContent>
      <ReportOutgoingsTab
        dateRange={dateRange}
        onDateRangeChange={setDateRange}
        outgoingsRows={outgoingsRows}
        outgoingsTotal={outgoingsTotal}
      />
    </ReportPageFrame>
  )
}
