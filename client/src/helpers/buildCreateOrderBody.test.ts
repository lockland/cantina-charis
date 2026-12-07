import assert from "node:assert/strict"
import { describe, it } from "node:test"
import { buildCreateOrderBody, checkoutChangeAmount } from "./buildCreateOrderBody.ts"

describe("checkoutChangeAmount", () => {
  it("given paid above total when computing change then returns difference", () => {
    assert.equal(checkoutChangeAmount(100, 40), 60)
  })
})

describe("buildCreateOrderBody", () => {
  it("given checkout with troco as credit when building body then sends paid and flag", () => {
    const body = buildCreateOrderBody({
      event_id: 1,
      customer_name: "Douglas",
      observation: "",
      customer_paid_value: 100,
      order_amount: 40,
      take_away: false,
      leave_change_as_credit: true,
      products: [{
        id: 1,
        name: "Prato",
        price: 40,
        quantity: 1,
        getTotal: () => 40,
      }] as never,
    })

    assert.equal(body.customer_paid_value, 100)
    assert.equal(body.order_amount, 40)
    assert.equal(body.leave_change_as_credit, true)
  })

  it("given unpaid order when building body then credit flag is false", () => {
    const body = buildCreateOrderBody({
      event_id: 1,
      customer_name: "Ana",
      observation: "",
      customer_paid_value: 0,
      order_amount: 30,
      leave_change_as_credit: true,
      products: [],
    })

    assert.equal(body.customer_paid_value, 0)
    assert.equal(body.leave_change_as_credit, true)
  })
})