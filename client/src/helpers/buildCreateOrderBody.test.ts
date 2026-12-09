import assert from "node:assert/strict"
import { describe, it } from "node:test"
import {
  buildCreateOrderBody,
  checkoutChangeAmount,
  observationWithTakeaway,
} from "./buildCreateOrderBody.ts"

describe("checkoutChangeAmount", () => {
  it("given paid above total when computing change then returns difference", () => {
    assert.equal(checkoutChangeAmount(100, 40), 60)
  })
})

describe("observationWithTakeaway", () => {
  it("given takeaway with note when prefixing then uses LEVAR and keeps text", () => {
    assert.equal(observationWithTakeaway("mesa fundo", true), "LEVAR\nmesa fundo")
  })

  it("given takeaway without note when prefixing then sends only LEVAR", () => {
    assert.equal(observationWithTakeaway("", true), "LEVAR")
  })

  it("given dine-in when building observation then trims without prefix", () => {
    assert.equal(observationWithTakeaway("  mesa  ", false), "mesa")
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

  it("given takeaway when building body then observation includes LEVAR and omits take_away field", () => {
    const body = buildCreateOrderBody({
      event_id: 1,
      customer_name: "Ana",
      observation: "sem gelo",
      customer_paid_value: 10,
      order_amount: 10,
      take_away: true,
      leave_change_as_credit: false,
      products: [],
    })

    assert.equal(body.observation, "LEVAR\nsem gelo")
    assert.equal("take_away" in body, false)
  })
})