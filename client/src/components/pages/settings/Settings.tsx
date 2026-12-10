import { Button, Group, Stack, Text, Title } from "@mantine/core"
import { AppNumberInput, AppSelect } from "../../../ui"
import { notifications } from "@mantine/notifications"
import { useEffect, useState } from "react"
import { fetchLocalPrinters, localPrinterBaseUrl } from "../../../helpers/localPrinter"
import {
  SUPPORTED_PRINTER_MANUFACTURERS,
  defaultPrintSettings,
  type DocumentFormat,
  type PrintSettings,
} from "../../../helpers/printSettingsStorage"
import { usePrintSettings } from "../../../hooks/usePrintSettings"

export default function Settings() {
  const { settings, setSettings } = usePrintSettings()
  const [draft, setDraft] = useState<PrintSettings>(settings)
  const [printers, setPrinters] = useState<string[]>([])
  const [printersError, setPrintersError] = useState<string | null>(null)
  const [loadingPrinters, setLoadingPrinters] = useState(true)

  useEffect(() => {
    setDraft(settings)
  }, [settings])

  useEffect(() => {
    let cancelled = false
    setLoadingPrinters(true)
    fetchLocalPrinters()
      .then((names) => {
        if (!cancelled) {
          setPrinters(names)
          setPrintersError(null)
        }
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setPrinters([])
          setPrintersError(error instanceof Error ? error.message : "Serviço de impressão indisponível.")
        }
      })
      .finally(() => {
        if (!cancelled) {
          setLoadingPrinters(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  const updatePrinterConfig = <K extends keyof PrintSettings["printerConfig"]>(
    field: K,
    value: PrintSettings["printerConfig"][K],
  ) => {
    setDraft((current) => ({
      ...current,
      printerConfig: { ...current.printerConfig, [field]: value },
    }))
  }

  const handleSave = () => {
    if (!draft.printerConfig.printer.trim()) {
      notifications.show({
        color: "red",
        title: "Impressão",
        message: "Selecione uma impressora.",
      })
      return
    }
    setSettings(draft)
    notifications.show({
      color: "green",
      title: "Configurações",
      message: "Impressão salva neste navegador.",
    })
  }

  const handleReset = () => {
    const defaults = defaultPrintSettings()
    if (draft.printerConfig.printer) {
      defaults.printerConfig.printer = draft.printerConfig.printer
    }
    setDraft(defaults)
  }

  return (
    <Stack spacing="md" maw={480}>
      <Title order={2}>Configurações</Title>
      <Text size="sm">
        As opções de impressão ficam salvas no armazenamento local deste navegador, como no gestor do iFood.
      </Text>

      <Title order={4}>Impressão</Title>
      {printersError && (
        <Text size="sm" color="red">
          {printersError} Verifique se o serviço de impressão em {localPrinterBaseUrl()} está em execução.
        </Text>
      )}

      <AppSelect
        label="Impressora"
        placeholder={loadingPrinters ? "Carregando…" : "Selecione"}
        data={printers}
        value={draft.printerConfig.printer || null}
        onChange={(value) => updatePrinterConfig("printer", value ?? "")}
        searchable
        nothingFound="Nenhuma impressora"
        disabled={loadingPrinters || printers.length === 0}
      />

      <AppSelect
        label="Fabricante"
        data={[...SUPPORTED_PRINTER_MANUFACTURERS]}
        value={draft.printerConfig.printerManufacturer}
        onChange={(value) =>
          updatePrinterConfig(
            "printerManufacturer",
            (value as PrintSettings["printerConfig"]["printerManufacturer"]) ?? "Epson",
          )
        }
      />

      <AppNumberInput
        label="Colunas"
        min={1}
        max={255}
        value={draft.printerConfig.numberOfColumns}
        onChange={(value) => updatePrinterConfig("numberOfColumns", Number(value) || 48)}
      />

      <AppNumberInput
        label="Tamanho da fonte"
        min={1}
        max={99}
        value={draft.printerConfig.fontSize}
        onChange={(value) => updatePrinterConfig("fontSize", Number(value) || 8)}
      />

      <AppSelect
        label="Formato da comanda (caixa)"
        data={[
          { value: "pdf", label: "PDF" },
          { value: "png", label: "PNG" },
        ]}
        value={draft.documentFormat}
        onChange={(value) =>
          setDraft((current) => ({
            ...current,
            documentFormat: (value as DocumentFormat) ?? "pdf",
          }))
        }
      />

      <Group>
        <Button onClick={handleSave}>Salvar</Button>
        <Button variant="default" onClick={handleReset}>
          Restaurar padrões
        </Button>
      </Group>
    </Stack>
  )
}