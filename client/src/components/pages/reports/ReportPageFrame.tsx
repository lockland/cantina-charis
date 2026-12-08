import { Text } from "@mantine/core"
import type { ReactNode } from "react"
import BackToReportsLink from "./BackToReportsLink"

interface ReportPageFrameProps {
  loading: boolean
  error: string | null
  /** Mantém filtros e tabela visíveis enquanto uma nova página é buscada. */
  keepContent?: boolean
  children: ReactNode
}

export function ReportPageFrame({ loading, error, keepContent = false, children }: ReportPageFrameProps) {
  const hideContentWhileLoading = loading && !keepContent

  return (
    <>
      <BackToReportsLink />
      {loading && <Text c="dimmed">{keepContent ? "Atualizando..." : "Carregando..."}</Text>}
      {error && <Text c="red" mb="md">{error}</Text>}
      {!hideContentWhileLoading && children}
    </>
  )
}
