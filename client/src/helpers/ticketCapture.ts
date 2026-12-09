import html2canvas from "html2canvas"
import { jsPDF } from "jspdf"

/** 48mm content width at ~203dpi — matches thermal ticket layout. */
export const TICKET_CAPTURE_WIDTH_PX = 384

export async function waitForCaptureLayout(): Promise<void> {
  if (typeof document !== "undefined" && document.fonts?.ready) {
    await document.fonts.ready
  }
  await new Promise<void>((resolve) => requestAnimationFrame(() => resolve()))
}

export async function captureTicketAsPng(element: HTMLElement): Promise<Blob> {
  await waitForCaptureLayout()
  const canvas = await html2canvas(element, {
    scale: 1,
    backgroundColor: "#ffffff",
    logging: false,
    useCORS: true,
  })
  return new Promise((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (!blob) {
        reject(new Error("Não foi possível gerar a imagem da comanda."))
        return
      }
      resolve(blob)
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

  const widthMm = 58
  const heightMm = (image.height / image.width) * widthMm
  const pdf = new jsPDF({
    orientation: "portrait",
    unit: "mm",
    format: [widthMm, Math.max(heightMm, 20)],
  })
  pdf.addImage(dataUrl, "PNG", 0, 0, widthMm, heightMm)
  return pdf.output("blob")
}