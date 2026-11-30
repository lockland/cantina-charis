import { useEffect, useState } from "react"
import { getEventsSummary } from "../../../hooks/useAPI"
import ReportEntry, { type ReportEntryData } from "../../../models/ReportEntry"
import ReportEntries from "../../../models/ReportsEntries"
import ReportSummariesTab from "./ReportSummariesTab"
import { ReportPageFrame } from "./ReportPageFrame"

export default function ReportSummaryPage() {
  const [summaryRows, setSummaryRows] = useState(new ReportEntries())
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    setLoading(true)
    setError(null)
    getEventsSummary()
      .then((response: unknown) => {
        const list = new ReportEntries()
        if (Array.isArray(response)) {
          response.forEach((entryData) => list.push(ReportEntry.buildFromData(entryData as ReportEntryData)))
        }
        setSummaryRows(list)
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Erro ao carregar"))
      .finally(() => setLoading(false))
  }, [])

  return (
    <ReportPageFrame loading={loading} error={error}>
      <ReportSummariesTab summaryRows={summaryRows} />
    </ReportPageFrame>
  )
}
