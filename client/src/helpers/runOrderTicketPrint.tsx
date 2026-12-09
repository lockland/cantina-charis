import { notifications } from "@mantine/notifications"
import { createRoot } from "react-dom/client"
import { flushSync } from "react-dom"
import { createRef, type RefObject } from "react"
import { OrderTicketPrint, type OrderTicketPrintMode } from "../components/orderTicket/OrderTicketPrint"
import type { OrderTicket } from "./orderTicket"
import { captureTicketBlob } from "./captureTicketBlob"
import { printTicketDocument } from "./localPrinter"
import { loadPrintSettings, printSettingsConfigured, type PrintSettings } from "./printSettingsStorage"
import { waitForCaptureLayout } from "./ticketCapture"

interface TicketMount {
  elementRef: RefObject<HTMLElement | null>
  setMode: (mode: OrderTicketPrintMode) => void
  unmount: () => void
}

function mountTicketHost(ticket: OrderTicket): TicketMount {
  const host = document.createElement("div")
  host.setAttribute("data-order-ticket-print-host", "true")
  document.body.appendChild(host)

  const elementRef = createRef<HTMLElement>()
  let mode: OrderTicketPrintMode = "hidden"
  const root = createRoot(host)

  const render = () => {
    root.render(<OrderTicketPrint ref={elementRef} ticket={ticket} mode={mode} />)
  }

  render()

  return {
    elementRef,
    setMode: (next) => {
      mode = next
      flushSync(render)
    },
    unmount: () => {
      queueMicrotask(() => {
        root.unmount()
        host.remove()
      })
    },
  }
}

function fallbackBrowserPrint(ticket: OrderTicket) {
  const mount = mountTicketHost(ticket)
  try {
    mount.setMode("print")
    window.print()
  } finally {
    window.setTimeout(() => mount.unmount(), 500)
  }
}

export async function runOrderTicketPrint(ticket: OrderTicket, settings?: PrintSettings): Promise<void> {
  const printSettings = settings ?? loadPrintSettings()
  if (!printSettingsConfigured(printSettings)) {
    notifications.show({
      color: "yellow",
      title: "Impressão",
      message: "Configure a impressora em Configurações antes de imprimir.",
    })
    return
  }

  const mount = mountTicketHost(ticket)
  try {
    mount.setMode("capture")
    await waitForCaptureLayout()
    const element = mount.elementRef.current
    if (!element) {
      throw new Error("Comanda não disponível para captura.")
    }
    const blob = await captureTicketBlob(element, printSettings.documentFormat)
    const result = await printTicketDocument(blob, printSettings.documentFormat, printSettings.printerConfig)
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
    fallbackBrowserPrint(ticket)
  } finally {
    mount.unmount()
  }
}