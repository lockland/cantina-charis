import { useEffect, useState } from "react"
import { getBalance } from "../../../hooks/useAPI"
import DailyBalanceEntry from "../../../models/DailyBalance"
import ReportBalanceTab from "./ReportBalanceTab"
import { ReportPageFrame } from "./ReportPageFrame"

export default function ReportBalancePage() {
  const [balance, setBalance] = useState<DailyBalanceEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    setLoading(true)
    setError(null)
    getBalance(7)
      .then((response: unknown) => {
        const list = Array.isArray(response)
          ? response.map((entryData) => DailyBalanceEntry.buildFromData(entryData as Parameters<typeof DailyBalanceEntry.buildFromData>[0]))
          : []
        setBalance(list)
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Erro ao carregar"))
      .finally(() => setLoading(false))
  }, [])

  return (
    <ReportPageFrame loading={loading} error={error}>
      <ReportBalanceTab balance={balance} />
    </ReportPageFrame>
  )
}
