import type { OrderProductsSlice } from "./orderProducts"
import { buildOrderTicket, type OrderTicket } from "./orderTicket"

export function sampleOrderProductsSlices(): OrderProductsSlice[] {
  return [
    {
      orderId: 42,
      createdAt: new Date("2026-12-09T12:30:00").toISOString(),
      observation: "sem cebola\nponto da carne",
      items: [
        {
          order_id: 42,
          customer_id: 1,
          product_id: 2,
          quantity: 2,
          product: { product_id: 2, product_name: "Prato feito", product_price: 12 },
        },
        {
          order_id: 42,
          customer_id: 1,
          product_id: 5,
          quantity: 1,
          product: { product_id: 5, product_name: "Refri mini", product_price: 2.5 },
        },
      ],
    },
    {
      orderId: 43,
      createdAt: new Date("2026-12-09T12:45:00").toISOString(),
      items: [
        {
          order_id: 43,
          customer_id: 1,
          product_id: 2,
          quantity: 1,
          product: { product_id: 2, product_name: "Prato feito", product_price: 12 },
        },
      ],
    },
  ]
}

export function buildSampleOrderTicket(): OrderTicket {
  return buildOrderTicket("Maria da Silva", sampleOrderProductsSlices(), 32.5)
}