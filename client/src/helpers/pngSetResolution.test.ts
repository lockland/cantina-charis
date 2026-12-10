import assert from "node:assert/strict"
import { describe, test } from "node:test"
import { setPngPixelsPerMeter } from "./pngSetResolution.ts"

/** PNG 1×1 válido gerado offline (assinatura + IHDR + IDAT + IEND). */
const MINIMAL_PNG = Uint8Array.from(
  atob(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==",
  ),
  (char) => char.charCodeAt(0),
)

describe("setPngPixelsPerMeter", () => {
  test("aumenta o arquivo ao inserir pHYs", () => {
    const patched = setPngPixelsPerMeter(MINIMAL_PNG, 7992)
    assert.ok(patched.length > MINIMAL_PNG.length)
    const chunkTypes: string[] = []
    let offset = 8
    while (offset + 8 <= patched.length) {
      const length =
        (patched[offset]! << 24) |
        (patched[offset + 1]! << 16) |
        (patched[offset + 2]! << 8) |
        patched[offset + 3]!
      const type = String.fromCharCode(
        patched[offset + 4]!,
        patched[offset + 5]!,
        patched[offset + 6]!,
        patched[offset + 7]!,
      )
      chunkTypes.push(type)
      if (type === "IEND") {
        break
      }
      offset += 12 + length
    }
    assert.deepEqual(chunkTypes.slice(0, 3), ["IHDR", "pHYs", "IDAT"])
  })
})