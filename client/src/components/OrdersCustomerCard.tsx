import { ActionIcon, Box, Button, Card, Divider, Menu, Stack, Text, Tooltip } from "@mantine/core"
import { CreditCardIcon } from "@primer/octicons-react"
import { useState } from "react"
import DecimalFormatter from "../helpers/Decimal"
import {
  ORDERS_CARD_MENU_RAIL_PX,
  ordersCardMenuActionIconStyles,
  paidOrderButtonStyles,
  payOrderButtonStyles,
} from "../helpers/ordersCardMenuButtonStyles"
import type { OrderProductsSlice } from "../helpers/orderProducts"
import { OrderItemsModal } from "./OrderItemsModal"
import { MenuDotsIcon } from "./orders/MenuDotsIcon"
import { OrderPrintMenuItem } from "./orderTicket/OrderPrintMenuItem"

interface OrdersCustomerCardProps {
  customerName: string
  orderCount: number
  totalAmount: number
  totalPaid: number
  productSlices: OrderProductsSlice[]
  paying: boolean
  payDisabled: boolean
  onPay: () => void
  onUnmerge?: () => void
}

function OrdersCustomerCard({
  customerName,
  orderCount,
  totalAmount,
  totalPaid,
  productSlices,
  paying,
  payDisabled,
  onPay,
  onUnmerge,
}: OrdersCustomerCardProps) {
  const [itemsModalOpen, setItemsModalOpen] = useState(false)
  const isPaid = totalPaid >= totalAmount
  const pendingAmount = Math.max(0, totalAmount - totalPaid)
  const cardBg = isPaid ? "var(--orders-card-paid-background-color)" : "var(--orders-card-background-color)"
  const dividerColor = isPaid ? "var(--orders-card-divider-on-paid)" : "var(--orders-card-divider-on-teal)"

  return (
    <Card
      w="100%"
      padding={0}
      radius="md"
      shadow="sm"
      withBorder={false}
      style={{
        minWidth: 200,
        backgroundColor: cardBg,
        overflow: "hidden",
      }}
    >
      <Stack spacing={0}>
        <Box px="sm" pt="xs" style={{ display: "flex", alignItems: "flex-start" }}>
          <Box style={{ width: ORDERS_CARD_MENU_RAIL_PX, flexShrink: 0 }} aria-hidden />
          <Stack spacing={6} align="center" style={{ flex: 1, minWidth: 0 }}>
            <Text
              ta="center"
              fw={700}
              size="lg"
              style={{ color: isPaid ? "var(--orders-card-paid-ink)" : "var(--orders-card-teal-title-color)" }}
            >
              {customerName}
            </Text>
            <Text ta="center" size="sm" fw={500} style={{ color: isPaid ? "var(--orders-card-paid-secondary)" : "var(--orders-card-on-teal-secondary)" }}>
              {orderCount} pedido{orderCount === 1 ? "" : "s"}
            </Text>
            <Text ta="center" fw={700} fz="xl" style={{ color: isPaid ? "var(--orders-card-paid-ink)" : "var(--orders-card-on-teal-primary)" }}>
              {DecimalFormatter.format(totalAmount)}
            </Text>
            {!isPaid && (
              <Text ta="center" size="sm" fw={500} style={{ color: "var(--orders-card-on-teal-subtle)" }}>
                Pendente {DecimalFormatter.format(pendingAmount)}
              </Text>
            )}
          </Stack>
          <Box style={{ width: ORDERS_CARD_MENU_RAIL_PX, flexShrink: 0, display: "flex", justifyContent: "flex-end" }}>
            <Menu shadow="md" width={200} position="bottom-end" withinPortal>
              <Menu.Target>
                <ActionIcon
                  variant="transparent"
                  size="lg"
                  radius="md"
                  aria-label="Mais opções do cliente"
                  styles={ordersCardMenuActionIconStyles(isPaid)}
                >
                  <MenuDotsIcon />
                </ActionIcon>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Item onClick={() => setItemsModalOpen(true)} aria-label="Exibir itens de todas as comandas em um modal">
                  Exibir itens
                </Menu.Item>
                <OrderPrintMenuItem
                  customerName={customerName}
                  orders={productSlices}
                  totalAmount={totalAmount}
                />
                {onUnmerge && <Menu.Item onClick={onUnmerge}>Desagrupar cliente</Menu.Item>}
              </Menu.Dropdown>
            </Menu>
          </Box>
        </Box>

        <OrderItemsModal
          opened={itemsModalOpen}
          onClose={() => setItemsModalOpen(false)}
          title={`Itens — ${customerName} (${orderCount} pedido${orderCount === 1 ? "" : "s"})`}
          slices={productSlices}
        />

        <Divider my="sm" style={{ borderColor: dividerColor }} />

        <Box px="sm" pb="md">
          <Tooltip label={isPaid ? "Todas as comandas já estão pagas" : "Registrar pagamento de todas as comandas"}>
            <span style={{ display: "block" }}>
              {isPaid ? (
                <Button
                  fullWidth
                  variant="outline"
                  color="dark"
                  disabled
                  uppercase
                  aria-label="Todas as comandas já estão pagas"
                  rightIcon={<CreditCardIcon size={18} />}
                  styles={paidOrderButtonStyles}
                >
                  Pago
                </Button>
              ) : (
                <Button
                  fullWidth
                  loading={paying}
                  disabled={payDisabled}
                  uppercase
                  onClick={onPay}
                  aria-label="Registrar pagamento de todas as comandas do cliente"
                  color="red"
                  variant="filled"
                  rightIcon={<CreditCardIcon size={18} />}
                  styles={payOrderButtonStyles}
                >
                  Pagar todas
                </Button>
              )}
            </span>
          </Tooltip>
        </Box>
      </Stack>
    </Card>
  )
}

export default OrdersCustomerCard
