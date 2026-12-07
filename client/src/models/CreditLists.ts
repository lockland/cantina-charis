import { moneyAmount } from "../helpers/money"

export interface CreditCustomer {
  id: number
  name: string
}

export interface UnusedCredit {
  customer: CreditCustomer
  unusedCredit: number
}

export interface ConsumedPaidCredit {
  customer: CreditCustomer
  orderId: number
  eventName: string
  orderAmount: number
  paidByCredit: number
  paidValue: number
}

export interface ConsumedUnpaidOrder {
  orderId: number
  eventName: string
  orderDate: Date
  orderAmount: number
  paidValue: number
}

export interface ConsumedUnpaidCredit {
  customer: CreditCustomer
  unusedCredit: number
  orders: ConsumedUnpaidOrder[]
}

export interface CreditLists {
  unused: UnusedCredit[]
  consumedPaid: ConsumedPaidCredit[]
  consumedUnpaid: ConsumedUnpaidCredit[]
}

function asRecord(value: unknown): Record<string, unknown> {
  if (typeof value !== "object" || value === null) {
    return {}
  }
  return value as Record<string, unknown>
}

function asArray(value: unknown): unknown[] {
  return Array.isArray(value) ? value : []
}

function customerFromData(value: unknown): CreditCustomer {
  const record = asRecord(value)
  return {
    id: moneyAmount(record.id),
    name: typeof record.name === "string" ? record.name : "",
  }
}

export function emptyCreditLists(): CreditLists {
  return { unused: [], consumedPaid: [], consumedUnpaid: [] }
}

export function creditListsFromData(payload: unknown): CreditLists {
  const record = asRecord(payload)
  return {
    unused: asArray(record.unused).map((item) => {
      const row = asRecord(item)
      return {
        customer: customerFromData(row.customer),
        unusedCredit: moneyAmount(row.unused_credit),
      }
    }),
    consumedPaid: asArray(record.consumed_paid).map((item) => {
      const row = asRecord(item)
      return {
        customer: customerFromData(row.customer),
        orderId: moneyAmount(row.order_id),
        eventName: typeof row.event_name === "string" ? row.event_name : "",
        orderAmount: moneyAmount(row.order_amount),
        paidByCredit: moneyAmount(row.paid_by_credit),
        paidValue: moneyAmount(row.paid_value),
      }
    }),
    consumedUnpaid: asArray(record.consumed_unpaid).map((item) => {
      const row = asRecord(item)
      return {
        customer: customerFromData(row.customer),
        unusedCredit: moneyAmount(row.unused_credit),
        orders: asArray(row.orders).map((orderItem) => {
          const order = asRecord(orderItem)
          return {
            orderId: moneyAmount(order.order_id),
            eventName: typeof order.event_name === "string" ? order.event_name : "",
            orderDate: new Date(typeof order.order_date === "string" ? order.order_date : ""),
            orderAmount: moneyAmount(order.order_amount),
            paidValue: moneyAmount(order.paid_value),
          }
        }),
      }
    }),
  }
}
