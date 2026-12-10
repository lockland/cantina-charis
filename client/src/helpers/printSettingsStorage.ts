export const PRINT_SETTINGS_STORAGE_KEY = "cantina-charis.print-settings"
export const PRINT_SETTINGS_STORAGE_VERSION = 1

export const SUPPORTED_PRINTER_MANUFACTURERS = [
  "Bematech",
  "Brother",
  "Daruma",
  "Diebold",
  "Elgin",
  "Epson",
  "Gainscha",
  "Sweda",
  "Tanca",
] as const

export type PrinterManufacturer = (typeof SUPPORTED_PRINTER_MANUFACTURERS)[number]

export interface PrinterConfig {
  printer: string
  printerManufacturer: PrinterManufacturer
  numberOfColumns: number
  fontSize: number
}

export type DocumentFormat = "pdf" | "png"

export interface PrintSettings {
  version: number
  printerConfig: PrinterConfig
  documentFormat: DocumentFormat
}

export function defaultPrintSettings(): PrintSettings {
  return {
    version: PRINT_SETTINGS_STORAGE_VERSION,
    printerConfig: {
      printer: "",
      printerManufacturer: "Epson",
      numberOfColumns: 48,
      fontSize: 8,
    },
    documentFormat: "pdf",
  }
}

function clampInt(value: unknown, min: number, max: number, fallback: number): number {
  if (typeof value !== "number" || !Number.isFinite(value)) {
    return fallback
  }
  const rounded = Math.trunc(value)
  if (rounded < min || rounded > max) {
    return fallback
  }
  return rounded
}

function isManufacturer(value: string): value is PrinterManufacturer {
  return (SUPPORTED_PRINTER_MANUFACTURERS as readonly string[]).includes(value)
}

export function normalizePrintSettings(raw: unknown): PrintSettings {
  const defaults = defaultPrintSettings()
  if (!raw || typeof raw !== "object") {
    return defaults
  }
  const record = raw as Record<string, unknown>
  const printerConfigRaw =
    record.printerConfig && typeof record.printerConfig === "object"
      ? (record.printerConfig as Record<string, unknown>)
      : {}

  const manufacturer =
    typeof printerConfigRaw.printerManufacturer === "string" &&
    isManufacturer(printerConfigRaw.printerManufacturer)
      ? printerConfigRaw.printerManufacturer
      : defaults.printerConfig.printerManufacturer

  const documentFormat = record.documentFormat === "png" ? "png" : "pdf"

  return {
    version: PRINT_SETTINGS_STORAGE_VERSION,
    printerConfig: {
      printer: typeof printerConfigRaw.printer === "string" ? printerConfigRaw.printer : "",
      printerManufacturer: manufacturer,
      numberOfColumns: clampInt(printerConfigRaw.numberOfColumns, 1, 255, defaults.printerConfig.numberOfColumns),
      fontSize: clampInt(printerConfigRaw.fontSize, 1, 99, defaults.printerConfig.fontSize),
    },
    documentFormat,
  }
}

export function loadPrintSettings(): PrintSettings {
  if (typeof localStorage === "undefined") {
    return defaultPrintSettings()
  }
  try {
    const raw = localStorage.getItem(PRINT_SETTINGS_STORAGE_KEY)
    if (!raw) {
      return defaultPrintSettings()
    }
    return normalizePrintSettings(JSON.parse(raw) as unknown)
  } catch {
    return defaultPrintSettings()
  }
}

export function savePrintSettings(settings: PrintSettings): void {
  const payload: PrintSettings = {
    ...normalizePrintSettings(settings),
    version: PRINT_SETTINGS_STORAGE_VERSION,
  }
  localStorage.setItem(PRINT_SETTINGS_STORAGE_KEY, JSON.stringify(payload))
}

export function printSettingsConfigured(settings: PrintSettings): boolean {
  return settings.printerConfig.printer.trim().length > 0
}