import assert from "node:assert/strict"
import { test } from "node:test"
import { observationLinesForPrint } from "./observationPrintLines.ts"

test("prefixes each line and keeps a blank line between text", () => {
  assert.deepEqual(observationLinesForPrint("sem cebola\n\nsem gelo"), [
    "* sem cebola",
    "* ",
    "* sem gelo",
  ])
})

test("treats CRLF as a line break and drops one trailing break", () => {
  assert.deepEqual(observationLinesForPrint("sem cebola\r\nponto da carne\n"), [
    "* sem cebola",
    "* ponto da carne",
  ])
})

test("drops a note that is only line breaks or spaces", () => {
  assert.deepEqual(observationLinesForPrint("\n"), [])
  assert.deepEqual(observationLinesForPrint("  \n"), [])
})
