import { Group, Stack, Text } from "@mantine/core"
import { aggregateOrderProducts, type OrderProductsSlice } from "../helpers/orderProducts"

const nameColor = "#1f2937"
const qtyColor = "#475569"
const emptyColor = "#64748b"

/** Lista agregada: uma linha por produto, nome à esquerda e quantidade à direita. */
export function OrderProductsListContent({ slices }: { slices: OrderProductsSlice[] }) {
  const hasAny = slices.some((slice) => (slice.items?.length ?? 0) > 0)
  if (!hasAny) {
    return (
      <Text size="sm" style={{ color: emptyColor }}>
        Nenhum item neste pedido.
      </Text>
    )
  }

  const lines = aggregateOrderProducts(slices)

  return (
    <Stack spacing="xs">
      {lines.map((line) => (
        <Group key={line.productId} position="apart" align="flex-start" noWrap spacing="md">
          <Text size="sm" lh={1.45} style={{ color: nameColor, flex: 1 }}>
            {line.name}
          </Text>
          <Text size="sm" fw={700} ta="right" style={{ color: qtyColor, fontVariantNumeric: "tabular-nums" }}>
            {line.quantity}×
          </Text>
        </Group>
      ))}
    </Stack>
  )
}
