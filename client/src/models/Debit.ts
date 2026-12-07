import DecimalFormatter from "../helpers/Decimal"
import { moneyAmount } from "../helpers/money"
import DebitOrder, { DebitOrderType } from "./DebitOrder"

export interface DebitType {
  customer: {
    id: number,
    name: string
  },
  total: unknown,
  credit?: unknown,
  orders: DebitOrderType[]
}

export default class Debit {
  customer: { id: number, name: string }
  total: number
  orders: DebitOrderType[]
  credit: number

  constructor(
    customer: { id: number, name: string },
    total: unknown,
    orders: DebitOrderType[] = [],
    credit: unknown = 0,
  ) {
    this.customer = customer
    this.total = moneyAmount(total)
    this.orders = []
    this.credit = moneyAmount(credit)
    this.addOrders(orders)
  }

  addOrders(orders: DebitOrderType[]): void {
    this.orders = orders.map((orderData) => DebitOrder.buildFromData(orderData))
  }

  static buildFromData({ customer, total, orders, credit }: DebitType): Debit {
    return new Debit(customer, total, orders, moneyAmount(credit))
  }

  getFormattedTotal(): string {
    return DecimalFormatter.format(this.total)
  }
}