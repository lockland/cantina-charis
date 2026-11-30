import { Box, Button, Group, Space, Table, Text, Title } from "@mantine/core"
import { AppTextarea } from "../../../ui"
import { deliveryOrder, getPendingOrders } from "../../../hooks/useAPI"
import { useOrdersSocket } from "../../../hooks/useOrdersSocket"
import {
  notifyNewOrderFromCashRegister,
  primeKitchenAudioFromUserGesture,
} from "../../../helpers/newOrderKitchenSignal"
import CustomSimpleGrid from "../../CustomSimpleGrid"
import { useCallback, useEffect, useState } from "react"
import type { OrderApiRecord } from "../../../models/Order"
import type { ProductType } from "../../../models/Product"
import { orderViewFromApi, type OrderView } from "../../../helpers/orderView"
import DecimalFormatter from "../../../helpers/Decimal"
import { useSession } from "../../../hooks/useSession"

function ordersFromPayload(payload: unknown): OrderView[] {
  if (!Array.isArray(payload)) {
    return []
  }
  return payload.map((record) => orderViewFromApi(record as OrderApiRecord))
}

function Orders() {
  const [orders, setOrders] = useState<OrderView[]>([])
  const { openEvent, openEventHydrated } = useSession()
  const eventId = openEvent.event_id

  const fetchOrders = useCallback(() => {
    if (!openEventHydrated || eventId <= 0) {
      return
    }
    getPendingOrders(eventId).then((response: unknown) => {
      setOrders(ordersFromPayload(response))
    })
  }, [eventId, openEventHydrated])

  useEffect(() => {
    fetchOrders()
  }, [fetchOrders])

  useEffect(() => {
    const unlock = () => {
      primeKitchenAudioFromUserGesture()
    }
    window.addEventListener("pointerdown", unlock)
    return () => window.removeEventListener("pointerdown", unlock)
  }, [])

  useOrdersSocket(eventId, fetchOrders, notifyNewOrderFromCashRegister)

  const markDelivered = (orderId: number) => {
    deliveryOrder(orderId).then(() => fetchOrders())
  }

  return (
    <Box>
      <Text size="sm" c="dimmed" mb="sm">
        Toque ou clique uma vez nesta página para ativar o som de novo pedido (exigência do navegador).
      </Text>
      <CustomSimpleGrid cols={5}>
        {orders.map((order) => (
          <Box key={order.orderId}>
            <Box bg="var(--generic-blue)" py="sm">
              <Title order={2} align="center">{order.customerName}</Title>
              <Text align="center">{DecimalFormatter.format(order.amount)}</Text>
            </Box>
            <Box bg="var(--generic-blue)" p="sm">
              <Group w="100%" position="right" mb="md">
                <Button onClick={() => markDelivered(order.orderId)} fullWidth>Pronto</Button>
              </Group>

              {order.observation && (
                <Box>
                  <AppTextarea
                    size="md"
                    label="Observações"
                    placeholder="Observações"
                    defaultValue={order.observation}
                    readOnly
                  />
                  <Space mt="xl" />
                </Box>
              )}

              <Table striped withColumnBorders bg="var(--secondary-background-color)">
                <thead>
                  <tr>
                    <th>Produto</th>
                    <th>Quantidade</th>
                  </tr>
                </thead>
                <tbody>
                  {order.items.map((item: ProductType) => (
                    <tr key={item.product.product_id}>
                      <td>{item.product.product_name}</td>
                      <td>{item.quantity}</td>
                    </tr>
                  ))}
                </tbody>
              </Table>
              <Space />
            </Box>
          </Box>
        ))}
      </CustomSimpleGrid>
    </Box>
  )
}

export default Orders
