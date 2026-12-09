import type { DocumentFormat } from "./printSettingsStorage"
import { captureTicketAsPdf, captureTicketAsPng } from "./ticketCapture"

export async function captureTicketBlob(
  element: HTMLElement,
  documentFormat: DocumentFormat,
): Promise<Blob> {
  return documentFormat === "png" ? captureTicketAsPng(element) : captureTicketAsPdf(element)
}