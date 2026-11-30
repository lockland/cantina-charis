import { Box } from "@mantine/core"
import { EllipsisIcon } from "@primer/octicons-react"

export function MenuDotsIcon() {
  return (
    <Box
      component="span"
      style={{
        display: "inline-flex",
        transform: "rotate(90deg)",
        color: "inherit",
      }}
    >
      <EllipsisIcon size={18} fill="currentColor" />
    </Box>
  )
}
