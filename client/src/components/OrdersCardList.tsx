import { useCallback, useEffect, useMemo, useRef, useState } from "react"
import { deleteOrder, deliveryOrder, getActiveOrders, payOrder } from "../hooks/useAPI"
import { useOrdersSocket } from "../hooks/useOrdersSocket"
import { useSession } from "../hooks/useSession"
import { showNotification } from "../ui"
import type { OrderApiRecord } from "../models/Order"
import { groupOrdersByCustomer, orderViewFromApi, type OrderView } from "../helpers/orderView"
import OrdersCard from "./OrdersCard"
import OrdersCustomerCard from "./OrdersCustomerCard"
import CustomSimpleGrid from "./CustomSimpleGrid"
import { ConfirmTypedDeleteModal } from "./orders/ConfirmTypedDeleteModal"

function ordersFromPayload(payload: unknown): OrderView[] {
  if (!Array.isArray(payload)) {
    return []
  }
  return payload.map((record) => orderViewFromApi(record as OrderApiRecord))
}

function OrdersCardList() {
  const [orders, setOrders] = useState<OrderView[]>([])
  const [mergedCustomerIds, setMergedCustomerIds] = useState<number[]>([])
  const [busyOrderId, setBusyOrderId] = useState<number | null>(null)
  const [batchPaying, setBatchPaying] = useState(false)
  const [orderPendingDelete, setOrderPendingDelete] = useState<OrderView | null>(null)
  const [deleting, setDeleting] = useState(false)
  const batchPayInProgressRef = useRef(false)
  const { openEvent, openEventHydrated } = useSession()
  const eventId = openEvent.event_id

  const fetchOrders = useCallback(() => {
    if (!openEventHydrated || eventId <= 0) {
      return
    }
    getActiveOrders(eventId).then((response: unknown) => {
      setOrders(ordersFromPayload(response))
    })
  }, [eventId, openEventHydrated])

  const refreshOrders = useCallback(() => {
    if (!batchPayInProgressRef.current) {
      fetchOrders()
    }
  }, [fetchOrders])

  const groups = useMemo(() => groupOrdersByCustomer(orders), [orders])
  const mergedCustomerIdsSet = useMemo(() => new Set(mergedCustomerIds), [mergedCustomerIds])

  const toggleCustomerMerge = useCallback((customerId: number) => {
    setMergedCustomerIds((current) =>
      current.includes(customerId)
        ? current.filter((id) => id !== customerId)
        : [...current, customerId]
    )
  }, [])

  const runOrderAction = useCallback(async (orderId: number, action: () => Promise<unknown>) => {
    setBusyOrderId(orderId)
    try {
      await action()
      fetchOrders()
    } finally {
      setBusyOrderId(null)
    }
  }, [fetchOrders])

  const payCustomerOrders = useCallback(async (orderIds: number[]) => {
    batchPayInProgressRef.current = true
    setBatchPaying(true)
    try {
      await Promise.all(orderIds.map((orderId) => payOrder(orderId)))
      fetchOrders()
    } catch (error) {
      const message = error instanceof Error ? error.message : "Falha ao pagar as comandas"
      showNotification({
        title: "Falha ao pagar comandas",
        message,
        color: "red",
      })
    } finally {
      batchPayInProgressRef.current = false
      setBatchPaying(false)
    }
  }, [fetchOrders])

  const confirmDelete = useCallback(async () => {
    if (!orderPendingDelete) return
    setDeleting(true)
    try {
      await deleteOrder(orderPendingDelete.orderId)
      setOrderPendingDelete(null)
      fetchOrders()
    } finally {
      setDeleting(false)
    }
  }, [fetchOrders, orderPendingDelete])

  useEffect(() => {
    fetchOrders()
  }, [fetchOrders])

  useOrdersSocket(eventId, refreshOrders)

  const cards = groups.flatMap((group) => {
    if (mergedCustomerIdsSet.has(group.customerId)) {
      return [(
        <OrdersCustomerCard
          key={`group-${group.customerId}`}
          customerName={group.customerName}
          orderCount={group.orderIds.length}
          totalAmount={group.totalAmount}
          totalPaid={group.totalPaid}
          paying={batchPaying}
          payDisabled={group.orderIds.length === 0}
          productSlices={group.orders.map((order) => ({
            orderId: order.orderId,
            items: order.items,
            createdAt: order.createdAt,
            observation: order.observation,
          }))}
          onPay={() => void payCustomerOrders(group.orderIds)}
          onUnmerge={() => toggleCustomerMerge(group.customerId)}
        />
      )]
    }

    return group.orders.map((order, index) => (
      <OrdersCard
        key={order.orderId || `ord-${group.customerId}-${index}`}
        order={order}
        busy={busyOrderId === order.orderId}
        canMerge={group.orderIds.length > 1}
        onPay={() => void runOrderAction(order.orderId, () => payOrder(order.orderId))}
        onDelivered={() => void runOrderAction(order.orderId, () => deliveryOrder(order.orderId))}
        onDelete={() => setOrderPendingDelete(order)}
        onMergeCustomer={() => toggleCustomerMerge(group.customerId)}
      />
    ))
  })

  return (
    <>
      <CustomSimpleGrid m={10} cols={4}>{cards}</CustomSimpleGrid>
      <ConfirmTypedDeleteModal
        opened={orderPendingDelete !== null}
        title="Excluir pedido"
        description="O pedido será cancelado. Esta ação não pode ser desfeita."
        submitting={deleting}
        onCancel={() => {
          if (!deleting) setOrderPendingDelete(null)
        }}
        onConfirm={() => void confirmDelete()}
      />
    </>
  )
}

export default OrdersCardList
