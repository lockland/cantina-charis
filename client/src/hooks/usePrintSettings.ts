import { useCallback, useEffect, useState } from "react"
import {
  loadPrintSettings,
  savePrintSettings,
  type PrintSettings,
} from "../helpers/printSettingsStorage"

const printSettingsChangedEvent = "cantina-charis:print-settings-changed"

export function usePrintSettings() {
  const [settings, setSettingsState] = useState<PrintSettings>(() => loadPrintSettings())

  useEffect(() => {
    const sync = () => setSettingsState(loadPrintSettings())
    window.addEventListener(printSettingsChangedEvent, sync)
    return () => window.removeEventListener(printSettingsChangedEvent, sync)
  }, [])

  const setSettings = useCallback((next: PrintSettings) => {
    savePrintSettings(next)
    setSettingsState(loadPrintSettings())
    window.dispatchEvent(new Event(printSettingsChangedEvent))
  }, [])

  return { settings, setSettings }
}