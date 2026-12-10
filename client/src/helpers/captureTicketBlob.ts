import type { DocumentFormat } from "./printSettingsStorage"

export async function captureTicketBlob(
  element: HTMLElement,
  documentFormat: DocumentFormat,
): Promise<import("./ticketCapture").TicketCapture> {
  const { captureTicketAsPdf, captureTicketAsPng } = await import("./ticketCapture")
  return documentFormat === "png" ? captureTicketAsPng(element) : captureTicketAsPdf(element)
}