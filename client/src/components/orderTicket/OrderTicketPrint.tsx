import { Stack, Text } from "@mantine/core"
import { forwardRef } from "react"
import { observationLinesForPrint } from "../../helpers/observationPrintLines"
import type { OrderTicket } from "../../helpers/orderTicket"
import "./OrderTicketPrint.css"

export type OrderTicketPrintMode = "hidden" | "print" | "capture"

interface OrderTicketPrintProps {
  ticket: OrderTicket
  mode: OrderTicketPrintMode
}

function TicketDivider() {
  return <div className="order-ticket-print__divider" />
}

function printedObservations(ticket: OrderTicket) {
  return ticket.observations
    .map((observation) => ({
      orderId: observation.orderId,
      lines: observationLinesForPrint(observation.text),
    }))
    .filter((observation) => observation.lines.length > 0)
}

function ticketClassName(mode: OrderTicketPrintMode): string {
  if (mode === "print") {
    return "order-ticket-print order-ticket-print--active"
  }
  if (mode === "capture") {
    return "order-ticket-print order-ticket-print--capture"
  }
  return "order-ticket-print"
}

export const OrderTicketPrint = forwardRef<HTMLElement, OrderTicketPrintProps>(function OrderTicketPrint(
  { ticket, mode },
  ref,
) {
  const observations = printedObservations(ticket)

  return (
    <section ref={ref} className={ticketClassName(mode)} aria-hidden={mode === "hidden"}>
      <header className="order-ticket-print__header">
        <Text component="h1" className="order-ticket-print__title">
          COMANDA
        </Text>
      </header>

      <TicketDivider />
      <section className="order-ticket-print__customer-section">
        <Text className="order-ticket-print__customer-name">{ticket.customerName}</Text>
      </section>
      <TicketDivider />

      <header className="order-ticket-print__header">
        {ticket.orders.map((order) => (
          <div className="order-ticket-print__order" key={order.orderId}>
            <Text>Pedido #{order.orderId}</Text>
            {order.createdAtLabel && <Text>{order.createdAtLabel}</Text>}
          </div>
        ))}
      </header>

      <TicketDivider />

      {observations.length > 0 && (
        <>
          <section className="order-ticket-print__observations">
            <Text component="h2" className="order-ticket-print__observation-title">
              Observação
            </Text>
            <TicketDivider />
            {observations.map((observation) => (
              <div className="order-ticket-print__observation" key={observation.orderId}>
                {observation.lines.map((line, index) => (
                  <Text className="order-ticket-print__observation-line" key={`${observation.orderId}-${index}`}>
                    {line}
                  </Text>
                ))}
              </div>
            ))}
          </section>
          <TicketDivider />
        </>
      )}

      <section className="order-ticket-print__products-section">
        <div className="order-ticket-print__product order-ticket-print__product--heading">
          <Text className="order-ticket-print__product-name">Produto</Text>
          <Text className="order-ticket-print__quantity">Qtd.</Text>
        </div>
        <TicketDivider />
        <Stack spacing={4} className="order-ticket-print__products">
          {ticket.products.length > 0 ? (
            ticket.products.map((product) => (
              <div className="order-ticket-print__product" key={product.productId}>
                <Text className="order-ticket-print__product-name">{product.name}</Text>
                <Text className="order-ticket-print__quantity">{product.quantity}×</Text>
              </div>
            ))
          ) : (
            <Text>Nenhum item neste pedido.</Text>
          )}
        </Stack>
      </section>

      <TicketDivider />
      <div className="order-ticket-print__total">
        <Text>Total</Text>
        <Text fw={700}>{ticket.totalLabel}</Text>
      </div>
    </section>
  )
})
