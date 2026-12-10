import fs from "node:fs"
import path from "node:path"
import { expect, test } from "@playwright/test"

const ARTIFACTS_DIR = path.join("e2e", "artifacts")

function writeArtifact(filename: string, buffer: Buffer) {
  fs.mkdirSync(ARTIFACTS_DIR, { recursive: true })
  fs.writeFileSync(path.join(ARTIFACTS_DIR, filename), buffer)
}

const PRINT_SETTINGS_STORAGE_KEY = "cantina-charis.print-settings"
const PRINT_SETTINGS_STORAGE_VERSION = 1

const MOCK_PRINTERS = { printers: ["PDF", "Epson-Thermal"], version: "0.0.2" }

test.describe("Configurações de impressão", () => {
  test.beforeEach(async ({ page }) => {
    await page.route("http://127.0.0.1:4013/printers", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify(MOCK_PRINTERS),
      })
    })
    await page.goto("/settings", { waitUntil: "networkidle" })
  })

  test("salva printerConfig no localStorage", async ({ page }) => {
    await page.getByLabel("Impressora").click()
    await page.getByRole("option", { name: "PDF" }).click()
    await page.getByLabel("Fabricante").click()
    await page.getByRole("option", { name: "Epson" }).click()
    await page.getByRole("button", { name: "Salvar" }).click()

    await expect(page.getByText("Impressão salva neste navegador.")).toBeVisible()

    const stored = await page.evaluate((key) => localStorage.getItem(key), PRINT_SETTINGS_STORAGE_KEY)
    expect(stored).toBeTruthy()
    const parsed = JSON.parse(stored ?? "{}") as {
      version: number
      documentFormat: string
      printerConfig: { printer: string; printerManufacturer: string }
    }
    expect(parsed.version).toBe(PRINT_SETTINGS_STORAGE_VERSION)
    expect(parsed.printerConfig.printer).toBe("PDF")
    expect(parsed.printerConfig.printerManufacturer).toBe("Epson")
    expect(parsed.documentFormat).toBe("pdf")

    await page.screenshot({ path: "e2e/test-results/settings-saved.png", fullPage: true })
  })
})

test.describe("Impressão via endpoint", () => {
  test("envia document e printerConfig ao POST /print", async ({ page }) => {
    let printBody: unknown

    await page.route("http://127.0.0.1:4013/printers", async (route) => {
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify(MOCK_PRINTERS),
      })
    })

    await page.route("http://127.0.0.1:4013/print", async (route) => {
      printBody = JSON.parse(route.request().postData() ?? "{}")
      await route.fulfill({
        status: 200,
        contentType: "application/json",
        body: JSON.stringify({ message: "Successfully printed", jobId: "MOCK-1", version: "0.0.2" }),
      })
    })

    await page.addInitScript(
      ({ key, value }) => {
        localStorage.setItem(key, value)
      },
      {
        key: PRINT_SETTINGS_STORAGE_KEY,
        value: JSON.stringify({
          version: PRINT_SETTINGS_STORAGE_VERSION,
          documentFormat: "pdf",
          printerConfig: {
            printer: "PDF",
            printerManufacturer: "Epson",
            numberOfColumns: 48,
            fontSize: 8,
          },
        }),
      },
    )

    await page.goto("/settings", { waitUntil: "networkidle" })
    await expect(page.getByLabel("Impressora")).toHaveValue("PDF")

    await page.evaluate(async () => {
      const { captureTicketAsPdf } = await import("/src/helpers/ticketCapture.ts")
      const section = document.createElement("section")
      section.className = "order-ticket-print order-ticket-print--capture"
      section.innerHTML = "<p>COMANDA E2E</p>"
      document.body.appendChild(section)
      const capture = await captureTicketAsPdf(section)
      section.remove()

      const { printTicketDocument } = await import("/src/helpers/localPrinter.ts")
      await printTicketDocument(
        capture.blob,
        "pdf",
        {
          printer: "PDF",
          printerManufacturer: "Epson",
          numberOfColumns: 48,
          fontSize: 8,
        },
        capture.pageHeightMm,
      )
    })

    expect(printBody).toMatchObject({
      printerConfig: {
        printer: "PDF",
        printerManufacturer: "Epson",
        numberOfColumns: 48,
        fontSize: 8,
      },
      document: {
        contentType: "application/pdf",
        pageHeightMm: expect.any(Number),
      },
    })
    const base64 = (printBody as { document: { base64: string } }).document.base64
    expect(base64.length).toBeGreaterThan(10)
    writeArtifact("comanda-post-mock.pdf", Buffer.from(base64, "base64"))

    await page.screenshot({ path: "e2e/test-results/print-endpoint-mock.png", fullPage: true })
  })
})

test.describe("Layout da comanda", () => {
  test("grava PDF de exemplo em e2e/artifacts", async ({ page }) => {
    await page.goto("/", { waitUntil: "networkidle" })

    const base64 = await page.evaluate(async () => {
      const { captureSampleTicketPdfBase64 } = await import("/src/helpers/orderTicketCaptureFixture.ts")
      return captureSampleTicketPdfBase64()
    })

    expect(base64.length).toBeGreaterThan(100)
    writeArtifact("comanda-exemplo-layout.pdf", Buffer.from(base64, "base64"))
    const stats = fs.statSync(path.join(ARTIFACTS_DIR, "comanda-exemplo-layout.pdf"))
    expect(stats.size).toBeGreaterThan(500)
  })
})