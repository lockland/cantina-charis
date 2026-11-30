import { useCallback, useEffect, useState } from "react"
import { getAllEvents, getOrders } from "../../../hooks/useAPI"
import type { EventType } from "../../../models/Event"
import DecimalFormatter from "../../../helpers/Decimal"
import { SoldProductRow, buildSoldProductRows, type OrderForReport } from "./soldProductsReport"
import ReportSoldProductsTab from "./ReportSoldProductsTab"
import { ReportPageFrame } from "./ReportPageFrame"

export default function ReportSoldProductsPage() {
  const [eventOptions, setEventOptions] = useState<{ value: string; label: string }[]>([])
  const [soldProductsRows, setSoldProductsRows] = useState<SoldProductRow[]>([])
  const [soldProductsTotal, setSoldProductsTotal] = useState<string>("R$ 0,00")
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    setLoading(true)
    setError(null)
    getAllEvents()
      .then((response: EventType[]) => {
        setEventOptions(response.map((event) => ({ value: String(event.event_id), label: event.event_name })))
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Erro ao carregar"))
      .finally(() => setLoading(false))
  }, [])

  const handleEventSelect = useCallback(
    async (eventId: string | null) => {
      if (!eventId) return
      const eventName = eventOptions.find((o) => o.value === eventId)?.label ?? ""
      const orders = await getOrders(Number(eventId))
      const { rows, total } = buildSoldProductRows(orders as OrderForReport[], eventName)
      setSoldProductsRows(rows)
      setSoldProductsTotal(DecimalFormatter.format(total))
    },
    [eventOptions]
  )

  return (
    <ReportPageFrame loading={loading} error={error}>
      <ReportSoldProductsTab
        eventOptions={eventOptions}
        soldProductsRows={soldProductsRows}
        soldProductsTotal={soldProductsTotal}
        onEventSelect={handleEventSelect}
      />
    </ReportPageFrame>
  )
}
