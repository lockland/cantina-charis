import html2canvas from "html2canvas"
import {
  setPngPixelsPerMeter,
  THERMAL_CAPTURE_DPI,
  TICKET_CAPTURE_WIDTH_PX,
  TICKET_PRINTABLE_WIDTH_MM,
} from "./pngSetResolution"

export { TICKET_CAPTURE_WIDTH_PX, TICKET_PRINTABLE_WIDTH_MM as TICKET_PAGE_WIDTH_MM }

export interface TicketCapture {
  blob: Blob
  pageHeightMm: number
}

export async function waitForCaptureLayout(): Promise<void> {
  if (typeof document !== "undefined" && document.fonts?.ready) {
    await document.fonts.ready
  }
  await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()))
}

export async function captureTicketAsPng(element: HTMLElement): Promise<TicketCapture> {
  await waitForCaptureLayout()
  const layoutWidthPx = element.offsetWidth
  const scale =
    layoutWidthPx > 0 ? Math.max(TICKET_CAPTURE_WIDTH_PX / layoutWidthPx, 1) : 1
  const canvas = await html2canvas(element, {
    scale,
    backgroundColor: "#ffffff",
    logging: false,
    useCORS: true,
  })
  if (canvas.width === 0 || canvas.height === 0) {
    throw new Error("Não foi possível gerar a imagem da comanda.")
  }
  return new Promise<TicketCapture>((resolve, reject) => {
    canvas.toBlob(async (blob: Blob | null) => {
      if (!blob) {
        reject(new Error("Não foi possível gerar a imagem da comanda."))
        return
      }
      try {
        const pixelsPerMeter = Math.round(THERMAL_CAPTURE_DPI / 0.0254)
        const buffer = await blob.arrayBuffer()
        const withResolution = setPngPixelsPerMeter(new Uint8Array(buffer), pixelsPerMeter)
        resolve({
          blob: new Blob([withResolution], { type: "image/png" }),
          pageHeightMm: (canvas.height / canvas.width) * TICKET_PRINTABLE_WIDTH_MM,
        })
      } catch (error) {
        reject(error instanceof Error ? error : new Error("Falha ao definir resolução do PNG."))
      }
    }, "image/png")
  })
}

export async function captureTicketAsPdf(element: HTMLElement): Promise<TicketCapture> {
  const capture = await captureTicketAsPng(element)
  const dataUrl = await new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onloadend = () => {
      if (typeof reader.result !== "string") {
        reject(new Error("Falha ao preparar o PDF."))
        return
      }
      resolve(reader.result)
    }
    reader.onerror = () => reject(reader.error ?? new Error("Falha ao preparar o PDF."))
    reader.readAsDataURL(capture.blob)
  })

  const widthMm = TICKET_PRINTABLE_WIDTH_MM
  const pageHeightMm = Math.max(capture.pageHeightMm, 20)
  const { jsPDF } = await import("jspdf")
  const pdf = new jsPDF({
    orientation: "portrait",
    unit: "mm",
    format: [widthMm, pageHeightMm],
    compress: true,
  })
  pdf.addImage(dataUrl, "PNG", 0, 0, widthMm, capture.pageHeightMm, undefined, "FAST")
  return { blob: pdf.output("blob"), pageHeightMm }
}