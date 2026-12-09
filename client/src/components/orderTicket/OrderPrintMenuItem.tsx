import { Menu } from "@mantine/core"
import { notifications } from "@mantine/notifications"
import { useMemo, useRef, useState } from "react"
import { createPortal } from "react-dom"
import { flushSync } from "react-dom"
import { buildOrderTicket } from "../../helpers/orderTicket"
import type { OrderProductsSlice } from "../../helpers/orderProducts"
import { printTicketDocument } from "../../helpers/localPrinter"
import { printSettingsConfigured } from "../../helpers/printSettingsStorage"
import { captureTicketBlob } from "../../helpers/captureTicketBlob"
import { waitForCaptureLayout } from "../../helpers/ticketCapture"
import { useBrowserPrint } from "../../hooks/useBrowserPrint"
import { usePrintSettings } from "../../hooks/usePrintSettings"
import { OrderTicketPrint, type OrderTicketPrintMode } from "./OrderTicketPrint"

interface OrderPrintMenuItemProps {
  customerName: string
  orders: OrderProductsSlice[]
  totalAmount: number
}

export function OrderPrintMenuItem({ customerName, orders, totalAmount }: OrderPrintMenuItemProps) {
  const ticketRef = useRef<HTMLElement>(null)
  const { settings } = usePrintSettings()
  const { isPrinting, requestPrint } = useBrowserPrint()
  const [mode, setMode] = useState<OrderTicketPrintMode>("hidden")
  const [busy, setBusy] = useState(false)
  const ticket = useMemo(
    () => buildOrderTicket(customerName, orders, totalAmount),
    [customerName, orders, totalAmount],
  )

  const fallbackBrowserPrint = () => {
    flushSync(() => setMode("print"))
    requestPrint()
    setTimeout(() => setMode("hidden"), 500)
  }

  const handlePrint = async () => {
    if (!printSettingsConfigured(settings)) {
      notifications.show({
        color: "yellow",
        title: "Impressão",
        message: "Configure a impressora em Configurações antes de imprimir.",
      })
      return
    }
    setBusy(true)
    try {
      flushSync(() => setMode("capture"))
      await waitForCaptureLayout()
      const element = ticketRef.current
      if (!element) {
        throw new Error("Comanda não disponível para captura.")
      }
      const blob = await captureTicketBlob(element, settings.documentFormat)
      const result = await printTicketDocument(blob, settings.documentFormat, settings.printerConfig)
      notifications.show({
        color: "green",
        title: "Impressão",
        message: result.jobId ? `Enviado à impressora (${result.jobId}).` : "Enviado à impressora.",
      })
    } catch (error) {
      const message = error instanceof Error ? error.message : "Falha ao imprimir."
      notifications.show({
        color: "red",
        title: "Impressão",
        message: `${message} Usando impressão do navegador.`,
      })
      fallbackBrowserPrint()
    } finally {
      setMode("hidden")
      setBusy(false)
    }
  }

  const portalMode: OrderTicketPrintMode = isPrinting ? "print" : mode

  return (
    <>
      <Menu.Item closeMenuOnClick={false} onClick={() => void handlePrint()} disabled={busy}>
        Imprimir
      </Menu.Item>
      {createPortal(<OrderTicketPrint ref={ticketRef} ticket={ticket} mode={portalMode} />, document.body)}
    </>
  )
}