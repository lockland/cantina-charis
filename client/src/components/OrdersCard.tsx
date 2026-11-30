import {
  ActionIcon,
  Box,
  Button,
  Card,
  Divider,
  Group,
  Menu,
  Stack,
  Text,
  Tooltip,
} from "@mantine/core"
import {
  CalendarIcon,
  CheckIcon,
  CreditCardIcon,
  InfoIcon,
} from "@primer/octicons-react"
import { useState } from "react"
import DecimalFormatter from "../helpers/Decimal"
import { formatOrderCreatedAt } from "../helpers/formatOrderCreatedAt"
import {
  ORDERS_CARD_MENU_RAIL_PX,
  deliverOrderButtonStyles,
  ordersCardMenuActionIconStyles,
  paidOrderButtonStyles,
  payOrderButtonStyles,
} from "../helpers/ordersCardMenuButtonStyles"
import { orderIsPaid, type OrderView } from "../helpers/orderView"
import { OrderItemsModal } from "./OrderItemsModal"
import { MenuDotsIcon } from "./orders/MenuDotsIcon"
import { OrderPrintMenuItem } from "./orderTicket/OrderPrintMenuItem"

interface OrdersCardProps {
  order: OrderView
  busy: boolean
  canMerge: boolean
  onPay: () => void
  onDelete: () => void
  onDelivered: () => void
  onMergeCustomer?: () => void
}

function OrderCreatedAt({ createdAt, isPaid }: { createdAt: string; isPaid: boolean }) {
  const textStyle = {
    color: isPaid ? "var(--orders-card-paid-secondary)" : "rgba(255, 255, 255, 0.92)",
    textShadow: isPaid ? undefined : "var(--orders-card-on-teal-text-shadow)",
  }

  return (
    <Stack spacing={2} align="center">
      <Text ta="center" size="xs" fw={400} lh={1.3} style={textStyle}>
        Criado em:
      </Text>
      <Text ta="center" size="sm" fw={400} lh={1.3} style={{ ...textStyle, whiteSpace: "nowrap" }}>
        {formatOrderCreatedAt(createdAt)}
      </Text>
    </Stack>
  )
}

function OrdersCard({ order, busy, canMerge, onPay, onDelete, onDelivered, onMergeCustomer }: OrdersCardProps) {
  const [itemsModalOpen, setItemsModalOpen] = useState(false)
  const isPaid = orderIsPaid(order)
  const cardBg = isPaid ? "var(--orders-card-paid-background-color)" : "var(--orders-card-background-color)"
  const dividerColor = isPaid ? "var(--orders-card-divider-on-paid)" : "var(--orders-card-divider-on-teal)"
  const productSlices = [{
    orderId: order.orderId,
    items: order.items,
    createdAt: order.createdAt,
    observation: order.observation,
  }]

  const renderActionButtons = () => {
    const deliveredButton = !order.delivered && (
      <Tooltip label="Marcar pedido como pronto para entrega">
        <Button
          fullWidth
          variant="filled"
          color="violet"
          uppercase
          disabled={busy}
          onClick={onDelivered}
          aria-label="Marcar pedido como pronto para entrega"
          leftIcon={
            <Group spacing={4} noWrap>
              <CheckIcon size={18} />
            </Group>
          }
          styles={deliverOrderButtonStyles}
        >
          Pronto
        </Button>
      </Tooltip>
    )

    if (isPaid) {
      return (
        <Stack spacing="xs">
          <Tooltip label="Pedido já pago">
            <Button
              fullWidth
              variant="outline"
              color="dark"
              disabled
              uppercase
              aria-label="Sinalizar que o pedido já está pago"
              rightIcon={<CalendarIcon size={18} />}
              styles={paidOrderButtonStyles}
            >
              Pago
            </Button>
          </Tooltip>
          {deliveredButton}
        </Stack>
      )
    }

    return (
      <Stack spacing="xs">
        <Tooltip label="Registrar pagamento do pedido">
          <Button
            fullWidth
            loading={busy}
            uppercase
            onClick={onPay}
            aria-label="Registrar pagamento do pedido"
            color="red"
            variant="filled"
            rightIcon={<CreditCardIcon size={18} />}
            styles={payOrderButtonStyles}
          >
            Pagar
          </Button>
        </Tooltip>
        {deliveredButton}
      </Stack>
    )
  }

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
          <Stack spacing={4} align="center" style={{ flex: 1, minWidth: 0 }}>
            <Text
              ta="center"
              fw={700}
              size="md"
              style={{ color: isPaid ? "var(--orders-card-paid-ink)" : "var(--orders-card-teal-title-color)" }}
            >
              {order.customerName}
            </Text>
            {order.createdAt && <OrderCreatedAt createdAt={order.createdAt} isPaid={isPaid} />}
            <Text ta="center" fw={700} fz="xl" style={{ color: isPaid ? "var(--orders-card-paid-ink)" : "var(--orders-card-on-teal-primary)" }}>
              {DecimalFormatter.format(order.amount)}
            </Text>
            {order.observation && (
              <Group spacing={6} position="center" noWrap>
                <InfoIcon size={12} fill={isPaid ? "#470404" : "rgba(255,230,200,0.95)"} />
                <Text
                  ta="center"
                  size="sm"
                  fw={500}
                  style={{
                    color: isPaid ? "#470404" : "rgba(255, 230, 200, 0.95)",
                    whiteSpace: "pre-wrap",
                  }}
                >
                  {order.observation}
                </Text>
              </Group>
            )}
          </Stack>
          <Box style={{ width: ORDERS_CARD_MENU_RAIL_PX, flexShrink: 0, display: "flex", justifyContent: "flex-end" }}>
            <Menu shadow="md" width={200} position="bottom-end" withinPortal>
              <Menu.Target>
                <ActionIcon
                  variant="transparent"
                  size="lg"
                  radius="md"
                  aria-label="Mais opções do pedido"
                  styles={ordersCardMenuActionIconStyles(isPaid)}
                >
                  <MenuDotsIcon />
                </ActionIcon>
              </Menu.Target>
              <Menu.Dropdown>
                <Menu.Item color="red" onClick={onDelete}>
                  Excluir pedido
                </Menu.Item>
                <Menu.Item onClick={() => setItemsModalOpen(true)} aria-label="Exibir itens do pedido em um modal">
                  Exibir itens
                </Menu.Item>
                <OrderPrintMenuItem
                  customerName={order.customerName}
                  orders={productSlices}
                  totalAmount={order.amount}
                />
                {canMerge && onMergeCustomer && (
                  <Menu.Item onClick={onMergeCustomer}>Agrupar pedidos do cliente</Menu.Item>
                )}
              </Menu.Dropdown>
            </Menu>
          </Box>
        </Box>

        <OrderItemsModal
          opened={itemsModalOpen}
          onClose={() => setItemsModalOpen(false)}
          title={`Itens — ${order.customerName}`}
          slices={productSlices}
        />

        <Divider my="sm" style={{ borderColor: dividerColor }} />

        <Box px="sm" pb="md">{renderActionButtons()}</Box>
      </Stack>
    </Card>
  )
}

export default OrdersCard
