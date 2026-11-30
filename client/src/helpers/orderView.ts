import type { OrderApiRecord } from "../models/Order"
import type { ProductType } from "../models/Product"
import { moneyAmount } from "./money"

export interface OrderView {
  orderId: number
  customerId: number
  customerName: string
  amount: number
  paidValue: number
  observation: string
  delivered: boolean
  createdAt?: string
  items: ProductType[]
}

export interface CustomerOrderGroup {
  customerId: number
  customerName: string
  orderIds: number[]
  totalAmount: number
  totalPaid: number
  orders: OrderView[]
}

export function orderViewFromApi(record: OrderApiRecord): OrderView {
  return {
    orderId: record.order_id ?? 0,
    customerId: record.customer_id ?? record.customer?.customer_id ?? 0,
    customerName: record.customer?.customer_name ?? "",
    amount: moneyAmount(record.order_amount),
    paidValue: moneyAmount(record.paid_value),
    observation: record.observation ?? "",
    delivered: Boolean(record.deliveried),
    createdAt: record.created_at,
    items: record.order_items ?? [],
  }
}

export function groupOrdersByCustomer(orders: OrderView[]): CustomerOrderGroup[] {
  const groups = new Map<number, CustomerOrderGroup>()

  for (const order of orders) {
    const existing = groups.get(order.customerId)
    if (!existing) {
      groups.set(order.customerId, {
        customerId: order.customerId,
        customerName: order.customerName,
        orderIds: order.orderId ? [order.orderId] : [],
        totalAmount: order.amount,
        totalPaid: order.paidValue,
        orders: [order],
      })
      continue
    }

    existing.orders.push(order)
    if (order.orderId) {
      existing.orderIds.push(order.orderId)
    }
    existing.totalAmount += order.amount
    existing.totalPaid += order.paidValue
  }

  return Array.from(groups.values())
}

export function orderIsPaid(order: OrderView): boolean {
  return order.paidValue >= order.amount
}
