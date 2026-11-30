import { useEffect, useState } from "react"

export function useBrowserPrint() {
  const [isPrinting, setIsPrinting] = useState(false)

  useEffect(() => {
    if (!isPrinting) return

    const frame = window.requestAnimationFrame(() => {
      window.print()
      setIsPrinting(false)
    })

    return () => window.cancelAnimationFrame(frame)
  }, [isPrinting])

  return {
    isPrinting,
    requestPrint: () => setIsPrinting(true),
  }
}
