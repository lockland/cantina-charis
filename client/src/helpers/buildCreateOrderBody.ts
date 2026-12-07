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
  take_away: boolean
  leave_change_as_credit: boolean
  products: CreateOrderProductLine[]
}

export function checkoutChangeAmount(paid: unknown, orderTotal: unknown): number {
  return moneyAmount(paid) - moneyAmount(orderTotal)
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
    observation: values.observation ?? "",
    customer_paid_value: moneyAmount(values.customer_paid_value),
    order_amount: moneyAmount(values.order_amount),
    take_away: values.take_away === true,
    leave_change_as_credit: values.leave_change_as_credit === true,
    products,
  }
}