import type { DocumentFormat, PrinterConfig } from "./printSettingsStorage"

const DEFAULT_PRINTER_PORT = "4013"

export function localPrinterBaseUrl(): string {
  const port = import.meta.env.VITE_PRINTER_PORT ?? DEFAULT_PRINTER_PORT
  return `http://127.0.0.1:${port}`
}

export interface LocalPrinterListResponse {
  printers: string[]
  version: string
}

export async function fetchLocalPrinters(): Promise<string[]> {
  const response = await fetch(`${localPrinterBaseUrl()}/printers`)
  const body = (await response.json()) as LocalPrinterListResponse
  if (!response.ok) {
    throw new Error(typeof body === "object" && body !== null && "message" in body ? String((body as { message: string }).message) : "Não foi possível listar impressoras.")
  }
  return body.printers ?? []
}

function contentTypeForFormat(format: DocumentFormat): string {
  return format === "png" ? "image/png" : "application/pdf"
}

function blobToBase64(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onloadend = () => {
      const result = reader.result
      if (typeof result !== "string") {
        reject(new Error("Falha ao converter o documento."))
        return
      }
      const commaIndex = result.indexOf(",")
      resolve(commaIndex >= 0 ? result.slice(commaIndex + 1) : result)
    }
    reader.onerror = () => reject(reader.error ?? new Error("Falha ao ler o documento."))
    reader.readAsDataURL(blob)
  })
}

export async function printTicketDocument(
  blob: Blob,
  documentFormat: DocumentFormat,
  printerConfig: PrinterConfig,
  pageHeightMm?: number,
): Promise<{ jobId?: string; message: string }> {
  const base64 = await blobToBase64(blob)
  const response = await fetch(`${localPrinterBaseUrl()}/print`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      document: {
        contentType: contentTypeForFormat(documentFormat),
        base64,
        pageHeightMm,
      },
      printerConfig: {
        printer: printerConfig.printer,
        printerManufacturer: printerConfig.printerManufacturer,
        numberOfColumns: printerConfig.numberOfColumns,
        fontSize: printerConfig.fontSize,
      },
    }),
  })
  const body = (await response.json()) as { message?: string; jobId?: string; detail?: string }
  if (!response.ok) {
    const detail = body.detail ? `: ${body.detail}` : ""
    throw new Error(`${body.message ?? "Não foi possível imprimir."}${detail}`)
  }
  return { jobId: body.jobId, message: body.message ?? "Successfully printed" }
}