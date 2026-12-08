import assert from "node:assert/strict"
import { test } from "node:test"
import { buildSoldProductRows, mapSoldProductRowFromApi } from "./soldProductsReport.ts"

test("mapSoldProductRowFromApi converts numeric fields", () => {
  const row = mapSoldProductRowFromApi({
    event_name: "Feira",
    order_created_at: "2025-01-01T10:00:00Z",
    customer_name: "Ana",
    product_name: "Suco",
    price: "3.5" as unknown as number,
    quantity: "2" as unknown as number,
    subtotal: "7" as unknown as number,
  })
  assert.equal(row.price, 3.5)
  assert.equal(row.quantity, 2)
  assert.equal(row.subtotal, 7)
})

test("buildSoldProductRows keeps total revenue as sum of order amounts", () => {
  const { rows, total } = buildSoldProductRows(
    [
      {
        order_amount: 30,
        created_at: "2025-01-01T10:00:00Z",
        customer: { customer_name: "Ana" },
        order_items: [
          { quantity: 2, product: { product_name: "Suco", product_price: 3 } },
        ],
      },
      {
        order_amount: 20,
        created_at: "2025-01-01T11:00:00Z",
        customer: { customer_name: "Bob" },
        order_items: [
          { quantity: 1, product: { product_name: "Água", product_price: 2 } },
        ],
      },
    ],
    "Feira"
  )
  assert.equal(total, 50)
  assert.equal(rows.length, 2)
})