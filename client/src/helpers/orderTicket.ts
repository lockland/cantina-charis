import DecimalFormatter from "./Decimal"
import { formatOrderCreatedAt } from "./formatOrderCreatedAt"
import { aggregateOrderProducts, type AggregatedOrderProduct, type OrderProductsSlice } from "./orderProducts"

export interface OrderTicketLine {
  orderId: number
  createdAtLabel?: string
}

export interface OrderTicketObservation {
  orderId: number
  text: string
}

export interface OrderTicket {
  customerName: string
  orders: OrderTicketLine[]
  observations: OrderTicketObservation[]
  products: AggregatedOrderProduct[]
  totalLabel: string
}

export function buildOrderTicket(
  customerName: string,
  slices: OrderProductsSlice[],
  totalAmount: number,
): OrderTicket {
  return {
    customerName: customerName || "Não informado",
    orders: slices.map((slice) => ({
      orderId: slice.orderId,
      createdAtLabel: slice.createdAt ? formatOrderCreatedAt(slice.createdAt) : undefined,
    })),
    observations: slices
      .filter((slice) => Boolean(slice.observation))
      .map((slice) => ({ orderId: slice.orderId, text: slice.observation ?? "" })),
    products: aggregateOrderProducts(slices),
    totalLabel: DecimalFormatter.format(totalAmount),
  }
}
