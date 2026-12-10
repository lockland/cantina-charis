import html2canvas from "html2canvas"
import { jsPDF } from "jspdf"
import {
  setPngPixelsPerMeter,
  THERMAL_CAPTURE_DPI,
  TICKET_CAPTURE_WIDTH_PX,
  TICKET_PRINTABLE_WIDTH_MM,
} from "./pngSetResolution"

export { TICKET_CAPTURE_WIDTH_PX, TICKET_PRINTABLE_WIDTH_MM as TICKET_PAGE_WIDTH_MM }

export async function waitForCaptureLayout(): Promise<void> {
  if (typeof document !== "undefined" && document.fonts?.ready) {
    await document.fonts.ready
  }
  await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()))
}

export async function captureTicketAsPng(element: HTMLElement): Promise<Blob> {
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
  return new Promise((resolve, reject) => {
    canvas.toBlob(async (blob: Blob | null) => {
      if (!blob) {
        reject(new Error("Não foi possível gerar a imagem da comanda."))
        return
      }
      try {
        const pixelsPerMeter = Math.round(THERMAL_CAPTURE_DPI / 0.0254)
        const buffer = await blob.arrayBuffer()
        const withResolution = setPngPixelsPerMeter(new Uint8Array(buffer), pixelsPerMeter)
        resolve(new Blob([withResolution], { type: "image/png" }))
      } catch (error) {
        reject(error instanceof Error ? error : new Error("Falha ao definir resolução do PNG."))
      }
    }, "image/png")
  })
}

export async function captureTicketAsPdf(element: HTMLElement): Promise<Blob> {
  const pngBlob = await captureTicketAsPng(element)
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
    reader.readAsDataURL(pngBlob)
  })

  const image = new Image()
  await new Promise<void>((resolve, reject) => {
    image.onload = () => resolve()
    image.onerror = () => reject(new Error("Falha ao montar o PDF."))
    image.src = dataUrl
  })

  const widthMm = TICKET_PRINTABLE_WIDTH_MM
  const heightMm = (image.height / image.width) * widthMm
  const pdf = new jsPDF({
    orientation: "portrait",
    unit: "mm",
    format: [widthMm, Math.max(heightMm, 20)],
    compress: true,
  })
  pdf.addImage(dataUrl, "PNG", 0, 0, widthMm, heightMm, undefined, "FAST")
  return pdf.output("blob")
}