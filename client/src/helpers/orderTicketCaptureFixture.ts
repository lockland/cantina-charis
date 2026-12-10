import { observationLinesForPrint } from "./observationPrintLines"
import type { OrderTicket } from "./orderTicket"
import { buildSampleOrderTicket } from "./sampleOrderTicket"
import { captureTicketAsPdf } from "./ticketCapture"

function appendText(parent: HTMLElement, className: string, text: string, tag = "p") {
  const node = document.createElement(tag)
  node.className = className
  node.textContent = text
  parent.appendChild(node)
}

/** DOM espelhando OrderTicketPrint para captura em testes (Playwright), sem React. */
export function mountOrderTicketCaptureElement(ticket: OrderTicket): HTMLElement {
  const section = document.createElement("section")
  section.className = "order-ticket-print order-ticket-print--capture"

  const header = document.createElement("header")
  header.className = "order-ticket-print__header"
  appendText(header, "order-ticket-print__title", "COMANDA", "h1")
  section.appendChild(header)

  const divider = () => {
    const line = document.createElement("div")
    line.className = "order-ticket-print__divider"
    section.appendChild(line)
  }

  divider()
  const customerSection = document.createElement("section")
  customerSection.className = "order-ticket-print__customer-section"
  appendText(customerSection, "order-ticket-print__customer-name", ticket.customerName)
  section.appendChild(customerSection)
  divider()

  const ordersHeader = document.createElement("header")
  ordersHeader.className = "order-ticket-print__header"
  for (const order of ticket.orders) {
    const block = document.createElement("div")
    block.className = "order-ticket-print__order"
    appendText(block, "", `Pedido #${order.orderId}`)
    if (order.createdAtLabel) {
      appendText(block, "", order.createdAtLabel)
    }
    ordersHeader.appendChild(block)
  }
  section.appendChild(ordersHeader)
  divider()

  const observations = ticket.observations
    .map((observation) => ({
      orderId: observation.orderId,
      lines: observationLinesForPrint(observation.text),
    }))
    .filter((observation) => observation.lines.length > 0)

  if (observations.length > 0) {
    const obsSection = document.createElement("section")
    obsSection.className = "order-ticket-print__observations"
    appendText(obsSection, "order-ticket-print__observation-title", "Observação", "h2")
    divider()
    for (const observation of observations) {
      const block = document.createElement("div")
      block.className = "order-ticket-print__observation"
      for (const line of observation.lines) {
        appendText(block, "order-ticket-print__observation-line", line)
      }
      obsSection.appendChild(block)
    }
    section.appendChild(obsSection)
    divider()
  }

  const productsSection = document.createElement("section")
  productsSection.className = "order-ticket-print__products-section"
  const heading = document.createElement("div")
  heading.className = "order-ticket-print__product order-ticket-print__product--heading"
  appendText(heading, "order-ticket-print__product-name", "Produto")
  appendText(heading, "order-ticket-print__quantity", "Qtd.")
  productsSection.appendChild(heading)
  divider()
  const list = document.createElement("div")
  list.className = "order-ticket-print__products"
  for (const product of ticket.products) {
    const row = document.createElement("div")
    row.className = "order-ticket-print__product"
    appendText(row, "order-ticket-print__product-name", product.name)
    appendText(row, "order-ticket-print__quantity", `${product.quantity}×`)
    list.appendChild(row)
  }
  productsSection.appendChild(list)
  section.appendChild(productsSection)
  divider()

  const total = document.createElement("div")
  total.className = "order-ticket-print__total"
  appendText(total, "", "Total")
  appendText(total, "", ticket.totalLabel)
  section.appendChild(total)

  return section
}

/** Usado pelo Playwright para gravar PDF de layout em e2e/artifacts. */
export async function captureSampleTicketPdfBase64(): Promise<string> {
  const section = mountOrderTicketCaptureElement(buildSampleOrderTicket())
  document.body.appendChild(section)
  try {
    const { blob } = await captureTicketAsPdf(section)
    return await new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onloadend = () => {
        if (typeof reader.result !== "string") {
          reject(new Error("Falha ao ler PDF."))
          return
        }
        const comma = reader.result.indexOf(",")
        resolve(comma >= 0 ? reader.result.slice(comma + 1) : reader.result)
      }
      reader.onerror = () => reject(reader.error ?? new Error("Falha ao ler PDF."))
      reader.readAsDataURL(blob)
    })
  } finally {
    section.remove()
  }
}