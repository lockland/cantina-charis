import { Button, Group, Menu, Modal, NumberInput, Select, Stack, Text } from "@mantine/core"
import { useEffect, useMemo, useState } from "react"
import DecimalFormatter from "../helpers/Decimal"
import { formatOrderCreatedAt } from "../helpers/formatOrderCreatedAt"
import { showNotification } from "../ui"
import type { OrderProductsSlice } from "./OrderProductsList"

interface OrderPrintButtonProps {
  customerName: string
  orders: OrderProductsSlice[]
  totalAmount: number
}

interface AggregatedProduct {
  productId: number
  name: string
  quantity: number
}

interface PrinterConfig {
  printer: string
  printerManufacturer: string
  numberOfColumns: number
  fontSize: number
}

interface PrinterListResponse {
  printers: string[]
  version: string
  message?: string
  detail?: string
}

interface PrintResponse {
  message?: string
  detail?: string
  version?: string
}

const printerAPI = (import.meta.env.VITE_PRINTER_API_URL || "http://localhost:4013").replace(/\/$/, "")
const configStorageKey = "cantina-charis-printer-config"
const manufacturers = ["Bematech", "Brother", "Daruma", "Diebold", "Elgin", "Epson", "Gainscha", "Sweda", "Tanca"]

function aggregateProducts(orders: OrderProductsSlice[]): AggregatedProduct[] {
  const products = new Map<number, AggregatedProduct>()

  orders.forEach(({ items }) => {
    items.forEach((item) => {
      const current = products.get(item.product_id)
      if (current) {
        current.quantity += Number(item.quantity) || 0
      } else {
        products.set(item.product_id, {
          productId: item.product_id,
          name: item.product?.product_name?.trim() || "Produto",
          quantity: Number(item.quantity) || 0,
        })
      }
    })
  })

  return Array.from(products.values()).sort((a, b) =>
    a.name.localeCompare(b.name, "pt-BR", { sensitivity: "base" })
  )
}

function loadPrinterConfig(): PrinterConfig {
  const defaultConfig = { printer: "", printerManufacturer: "Epson", numberOfColumns: 48, fontSize: 8 }
  try {
    const stored = window.localStorage.getItem(configStorageKey)
    if (!stored) return defaultConfig
    const parsed: unknown = JSON.parse(stored)
    if (typeof parsed === "object" && parsed !== null) {
      const saved = parsed as Record<string, unknown>
      if (
        typeof saved.printer === "string" &&
        typeof saved.printerManufacturer === "string" &&
        typeof saved.numberOfColumns === "number" &&
        typeof saved.fontSize === "number"
      ) {
        return {
          printer: saved.printer,
          printerManufacturer: saved.printerManufacturer,
          numberOfColumns: saved.numberOfColumns,
          fontSize: saved.fontSize,
        }
      }
    }
    console.error("Configuração de impressora salva é inválida.")
  } catch (error) {
    console.error("Não foi possível carregar a configuração de impressora salva.", error)
  }
  return defaultConfig
}

function formatInvoice(customerName: string, orders: OrderProductsSlice[], products: AggregatedProduct[], totalAmount: number) {
  const lines = [
    "COMANDA",
    "",
    `Cliente: ${customerName || "Não informado"}`,
    "",
    ...orders.map((order) => `Pedido #${order.orderId}${order.createdAt ? ` - ${formatOrderCreatedAt(order.createdAt)}` : ""}`),
  ]
  const observations = orders.filter((order) => order.observation?.trim())
  if (observations.length > 0) {
    lines.push("", "OBSERVAÇÃO")
    observations.forEach((order) => lines.push(order.observation?.trim() || ""))
  }
  lines.push("", "Produto                 Qtd.", "------------------------------")
  products.forEach((product) => lines.push(`${product.name}  ${product.quantity}x`))
  if (products.length === 0) lines.push("Nenhum item neste pedido.")
  lines.push("", `Total: ${DecimalFormatter.format(totalAmount)}`)
  return lines.join("\n")
}

export function OrderPrintMenuItem({ customerName, orders, totalAmount }: OrderPrintButtonProps) {
  const products = useMemo(() => aggregateProducts(orders), [orders])
  const [opened, setOpened] = useState(false)
  const [printers, setPrinters] = useState<string[]>([])
  const [loadingPrinters, setLoadingPrinters] = useState(false)
  const [printing, setPrinting] = useState(false)
  const [errorMessage, setErrorMessage] = useState("")
  const [printerConfig, setPrinterConfig] = useState<PrinterConfig>(loadPrinterConfig)

  useEffect(() => {
    if (!opened) return
    let active = true
    setLoadingPrinters(true)
    setPrinters([])
    setErrorMessage("")

    fetch(`${printerAPI}/printers`)
      .then(async (response) => {
        const result = (await response.json()) as PrinterListResponse
        if (!response.ok) throw new Error(result.detail || result.message || response.statusText)
        return result.printers
      })
      .then((availablePrinters) => {
        if (active) {
          setPrinters(availablePrinters)
          setPrinterConfig((current) =>
            availablePrinters.includes(current.printer) ? current : { ...current, printer: "" }
          )
          if (availablePrinters.length === 0) setErrorMessage("Nenhuma impressora foi encontrada no CUPS.")
        }
      })
      .catch((error: unknown) => {
        if (active) setErrorMessage(error instanceof Error ? error.message : "Não foi possível carregar as impressoras.")
      })
      .finally(() => {
        if (active) setLoadingPrinters(false)
      })

    return () => {
      active = false
    }
  }, [opened])

  const handlePrint = async () => {
    if (!printerConfig.printer) {
      setErrorMessage("Selecione uma impressora.")
      return
    }
    if (printerConfig.printer !== "PDF" && !printerConfig.printerManufacturer) {
      setErrorMessage("Selecione o fabricante da impressora.")
      return
    }

    setPrinting(true)
    setErrorMessage("")
    try {
      const response = await fetch(`${printerAPI}/print`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          invoice: formatInvoice(customerName, orders, products, totalAmount),
          printerConfig,
        }),
      })
      const result = (await response.json()) as PrintResponse
      if (!response.ok) throw new Error(result.detail || result.message || response.statusText)

      try {
        window.localStorage.setItem(configStorageKey, JSON.stringify(printerConfig))
      } catch (error) {
        console.error("Não foi possível salvar a configuração de impressora.", error)
      }
      showNotification({ title: "Comanda impressa", message: result.message || "Impressão enviada para a fila." })
      setOpened(false)
    } catch (error) {
      const message = error instanceof Error ? error.message : "Não foi possível enviar a impressão."
      setErrorMessage(message)
      showNotification({ title: "Falha na impressão", message, color: "red" })
    } finally {
      setPrinting(false)
    }
  }

  return (
    <>
      <Menu.Item onClick={() => setOpened(true)}>Imprimir</Menu.Item>
      <Modal opened={opened} onClose={() => setOpened(false)} title="Imprimir comanda" centered>
        <Stack spacing="sm">
          <Select
            label="Impressora"
            placeholder={loadingPrinters ? "Carregando impressoras..." : "Selecione uma impressora"}
            data={printers}
            value={printerConfig.printer || null}
            onChange={(printer) => setPrinterConfig((current) => ({ ...current, printer: printer || "" }))}
            disabled={loadingPrinters || printing}
            searchable
            nothingFound="Nenhuma impressora encontrada"
          />
          <Select
            label="Fabricante"
            data={manufacturers}
            value={printerConfig.printerManufacturer}
            onChange={(printerManufacturer) =>
              setPrinterConfig((current) => ({ ...current, printerManufacturer: printerManufacturer || "" }))
            }
            disabled={printerConfig.printer === "PDF" || printing}
          />
          <Group grow>
            <NumberInput
              label="Colunas"
              min={1}
              max={255}
              precision={0}
              value={printerConfig.numberOfColumns}
              onChange={(value) =>
                setPrinterConfig((current) => ({ ...current, numberOfColumns: Number(value) || 48 }))
              }
              disabled={printing}
            />
            <NumberInput
              label="Tamanho da fonte"
              min={1}
              max={99}
              precision={0}
              value={printerConfig.fontSize}
              onChange={(value) => setPrinterConfig((current) => ({ ...current, fontSize: Number(value) || 8 }))}
              disabled={printing}
            />
          </Group>
          {errorMessage && (
            <Text size="sm" color="red" role="alert">
              {errorMessage}
            </Text>
          )}
          <Group position="right" mt="xs">
            <Button variant="default" onClick={() => setOpened(false)} disabled={printing}>
              Cancelar
            </Button>
            <Button onClick={handlePrint} loading={printing} disabled={loadingPrinters || printers.length === 0}>
              Imprimir
            </Button>
          </Group>
        </Stack>
      </Modal>
    </>
  )
}
