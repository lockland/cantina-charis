import { Text } from "@mantine/core"
import type { ReactNode } from "react"
import BackToReportsLink from "./BackToReportsLink"

interface ReportPageFrameProps {
  loading: boolean
  error: string | null
  keepContent?: boolean
  children: ReactNode
}

export function ReportPageFrame({ loading, error, keepContent = false, children }: ReportPageFrameProps) {
  const showContent = keepContent || (!loading && !error)

  return (
    <>
      <BackToReportsLink />
      {loading && <Text c="dimmed">Carregando...</Text>}
      {error && <Text c="red" mb="md">{error}</Text>}
      {showContent && children}
    </>
  )
}
