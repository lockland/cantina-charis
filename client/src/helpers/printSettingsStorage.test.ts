import assert from "node:assert/strict"
import { describe, it, beforeEach, afterEach } from "node:test"
import {
  PRINT_SETTINGS_STORAGE_KEY,
  defaultPrintSettings,
  loadPrintSettings,
  normalizePrintSettings,
  savePrintSettings,
} from "./printSettingsStorage.ts"

describe("printSettingsStorage", () => {
  const storage = new Map<string, string>()

  beforeEach(() => {
    storage.clear()
    Object.defineProperty(globalThis, "localStorage", {
      configurable: true,
      value: {
        getItem: (key: string) => storage.get(key) ?? null,
        setItem: (key: string, value: string) => {
          storage.set(key, value)
        },
        removeItem: (key: string) => {
          storage.delete(key)
        },
      },
    })
  })

  afterEach(() => {
    Reflect.deleteProperty(globalThis, "localStorage")
  })

  it("returns defaults when storage is empty", () => {
    assert.deepEqual(loadPrintSettings(), defaultPrintSettings())
  })

  it("round-trips saved settings", () => {
    const settings = defaultPrintSettings()
    settings.printerConfig.printer = "PDF"
    settings.documentFormat = "png"
    savePrintSettings(settings)
    assert.equal(storage.has(PRINT_SETTINGS_STORAGE_KEY), true)
    const loaded = loadPrintSettings()
    assert.equal(loaded.printerConfig.printer, "PDF")
    assert.equal(loaded.documentFormat, "png")
  })

  it("clamps invalid numbers on normalize", () => {
    const normalized = normalizePrintSettings({
      printerConfig: { printer: "X", printerManufacturer: "Epson", numberOfColumns: 999, fontSize: 0 },
      documentFormat: "pdf",
    })
    assert.equal(normalized.printerConfig.numberOfColumns, 48)
    assert.equal(normalized.printerConfig.fontSize, 8)
  })
})