import type OrderItemRow from "./OrderItemRow"
import type { ProductType } from "./Product"

export interface OrderFormValues {
  event_id: number
  customer_name: string
  observation: string
  customer_paid_value: string | number
  order_amount: string | number
  products: OrderItemRow[]
  take_away?: boolean
  leave_change_as_credit?: boolean
}

export interface OrderApiRecord {
  order_id?: number
  customer_id?: number
  order_amount?: string | number
  paid_value?: string | number
  observation?: string
  deliveried?: boolean
  created_at?: string
  order_items?: ProductType[]
  customer?: {
    customer_id?: number
    customer_name?: string
  }
}
