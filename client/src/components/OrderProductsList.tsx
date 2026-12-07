import { Group, Stack, Text } from "@mantine/core"
import { aggregateOrderProducts, type OrderProductsSlice } from "../helpers/orderProducts"

const nameColor = "#1f2937"
const qtyColor = "#475569"
const emptyColor = "#64748b"
const onDarkNameColor = "var(--main-color)"
const onDarkQtyColor = "rgba(240, 248, 255, 0.85)"

/** Lista agregada: uma linha por produto, nome à esquerda e quantidade à direita. */
export function OrderProductsListContent({
  slices,
  onDarkBackground = false,
}: {
  slices: OrderProductsSlice[]
  onDarkBackground?: boolean
}) {
  const name = onDarkBackground ? onDarkNameColor : nameColor
  const qty = onDarkBackground ? onDarkQtyColor : qtyColor
  const empty = onDarkBackground ? onDarkQtyColor : emptyColor
  const hasAny = slices.some((slice) => (slice.items?.length ?? 0) > 0)
  if (!hasAny) {
    return (
      <Text size="sm" style={{ color: empty }}>
        Nenhum item neste pedido.
      </Text>
    )
  }

  const lines = aggregateOrderProducts(slices)

  return (
    <Stack spacing="xs">
      {lines.map((line) => (
        <Group key={line.productId} position="apart" align="flex-start" noWrap spacing="md">
          <Text size="sm" lh={1.45} style={{ color: name, flex: 1 }}>
            {line.name}
          </Text>
          <Text size="sm" fw={700} ta="right" style={{ color: qty, fontVariantNumeric: "tabular-nums" }}>
            {line.quantity}×
          </Text>
        </Group>
      ))}
    </Stack>
  )
}
