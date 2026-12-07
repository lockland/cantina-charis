import { requestApi } from '../helpers/apiTransport';
import { readApiResult } from '../helpers/readApiResult';
import Event, { EventType } from '../models/Event';
import { OrderApiRecord, OrderFormValues } from '../models/Order';
import { OutgoingType } from '../models/Outgoing';
import { CustomerType } from '../models/Customer';
import { ProductDetails } from '../models/Product';
import type CustomerConsumption from '../models/CustomerPayment';
import OrderItemRow from '../models/OrderItemRow';
import { moneyAmount } from '../helpers/money';

const jsonHeaders = { 'Content-Type': 'application/json' }

async function fetcher<T>(url: string, options: RequestInit = {}): Promise<T> {
  const { status, body } = await requestApi(url, options)
  return readApiResult(status, body) as T
}

function openEventFromPayload(payload: unknown): Event {
  if (!Array.isArray(payload) || payload.length === 0) {
    return new Event()
  }
  return Event.buildFromData(payload[0] as EventType)
}

function fetcherJson<T>(method: 'POST' | 'PUT', url: string, body: unknown): Promise<T> {
  return fetcher(url, {
    method,
    headers: jsonHeaders,
    body: JSON.stringify(body),
  })
}

export function getAuthMe(): Promise<{ role: string; username: string }> {
  return fetcher<{ role: string; username: string }>('/api/auth/me')
}

export function getOpenEvent(): Promise<Event> {
  return fetcher("/api/events?open=true")
    .then(openEventFromPayload)
    .catch(() => new Event())
}

/** All events (open and closed) for comboboxes/reports. */
export function getAllEvents() {
  return fetcher<EventType[]>("/api/events")
}

export function createEvent(values: EventType) {
  return fetcherJson<EventType>('POST', '/api/events', values)
}

export function closeEvent(eventId: number) {
  return fetcher(`/api/events/${eventId}/close`, { method: "PUT" })
}

export function createOutgoing(values: OutgoingType) {
  return fetcherJson('POST', '/api/outgoings', values)
}

export function getOutgoings() {
  return fetcher<OutgoingType[]>("/api/outgoings")
}

export function getCustomerNames() {
  return fetcher<CustomerType[]>("/api/customers")
}

export function getEnabledProducts() {
  return fetcher<ProductDetails[]>("/api/products/enabled")
}

export function createOrder(values: OrderFormValues) {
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

  return fetcherJson('POST', '/api/orders', {
    event_id: values.event_id,
    customer_name: values.customer_name,
    observation: values.observation ?? "",
    customer_paid_value: moneyAmount(values.customer_paid_value),
    order_amount: moneyAmount(values.order_amount),
    take_away: values.take_away === true,
    leave_change_as_credit: values.leave_change_as_credit === true,
    products,
  })
}

export function getOrders(eventId: number) {
  return fetcher<OrderApiRecord[]>(`/api/events/${eventId}/orders`)
}

export function getOutgoingsByEvent(eventId: number) {
  return fetcher(`/api/events/${eventId}/outgoings`)
}

/** Despesas por período (datas inclusivas). from/to em YYYY-MM-DD. */
export function getOutgoingsByDateRange(from: string, to: string) {
  return fetcher(`/api/reports/outgoings?from=${encodeURIComponent(from)}&to=${encodeURIComponent(to)}`)
}

export function getPendingOrders(eventId: number) {
  return fetcher(`/api/events/${eventId}/orders/pending`)
}

/** Caixa: pedidos ativos do evento (event_id) + não entregues de outros eventos. */
export function getActiveOrders(eventId: number) {
  return fetcher(`/api/orders/active?event_id=${eventId}`)
}

export function deliveryOrder(orderId: number) {
  return fetcher(`/api/orders/${orderId}/done`, { method: "PUT" })
}

export function getProducts() {
  return fetcher<ProductDetails[]>("/api/products/")
}

export function createProduct(values: ProductDetails) {
  return fetcherJson('POST', '/api/products', values)
}

export function deleteProduct(productId: number) {
  return fetcher(`/api/products/${productId}`, { method: "DELETE" })
}

export function toggleProductStatus(productId: number) {
  return fetcher(`/api/products/${productId}/toggle`, { method: "PUT" })
}

export function updateProduct(values: ProductDetails) {
  return fetcherJson('PUT', '/api/products', values)
}

export function getDebits() {
  return fetcher("/api/debits")
}

export function payDebits(customerId: number, paidValue: number) {
  return fetcherJson('PUT', `/api/debits/${customerId}/pay`, { paid_value: paidValue })
}

export function applyCustomerCredit(customerId: number, amount: number) {
  return fetcherJson('POST', `/api/credits/${customerId}/use`, { amount })
}

export function payOrder(orderId: number) {
  return fetcher(`/api/orders/${orderId}/pay`, {
    method: "PUT",
  })
}

export function deleteOrder(orderId: number) {
  return fetcher(`/api/orders/${orderId}`, {
    method: "DELETE",
  })
}

export function getEventsSummary() {
  return fetcher("/api/reports/summaries")
}

export function getBalance(days: number) {
  return fetcher(`/api/reports/balance/${days}`)
}

export function getCustomerConsumption(customerId: string) {
  return fetcher<CustomerConsumption[]>(`/api/reports/consumption/${customerId}`)
}
