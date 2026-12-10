import type OrderItemRow from "../models/OrderItemRow"
import type { OrderFormValues } from "../models/Order"
import { moneyAmount } from "./money.ts"

export interface CreateOrderProductLine {
  id: number
  name: string
  quantity: number
  price: number
  total: number
}

export interface CreateOrderBody {
  event_id: number
  customer_name: string
  observation: string
  customer_paid_value: number
  order_amount: number
  leave_change_as_credit: boolean
  products: CreateOrderProductLine[]
}

export function checkoutChangeAmount(paid: unknown, orderTotal: unknown): number {
  return moneyAmount(paid) - moneyAmount(orderTotal)
}

const TAKEAWAY_OBSERVATION_PREFIX = "LEVAR"

/** Texto enviado na observação quando o pedido é para levar (prefixo na cozinha/comanda). */
export function observationWithTakeaway(typed: string, takeaway: boolean): string {
  const trimmed = typed.trim()
  if (!takeaway) {
    return trimmed
  }
  if (trimmed === "") {
    return TAKEAWAY_OBSERVATION_PREFIX
  }
  return `${TAKEAWAY_OBSERVATION_PREFIX}\n${trimmed}`
}

/** Monta o JSON de POST /api/orders (fonte única para o caixa e testes). */
export function buildCreateOrderBody(values: OrderFormValues): CreateOrderBody {
  const products = values.products.map((row) => {
    const line = row as OrderItemRow
    const price = moneyAmount(line.price)
    const quantity = moneyAmount(line.quantity)
    const total = typeof line.getTotal === "function" ? line.getTotal() : price * quantity
    return {
      id: moneyAmount(line.id),
      name: String(line.name ?? ""),
      quantity,
      price,
      total,
    }
  })

  return {
    event_id: values.event_id,
    customer_name: values.customer_name,
    observation: observationWithTakeaway(values.observation ?? "", values.take_away === true),
    customer_paid_value: moneyAmount(values.customer_paid_value),
    order_amount: moneyAmount(values.order_amount),
    leave_change_as_credit: values.leave_change_as_credit === true,
    products,
  }
}