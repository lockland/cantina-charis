import type { OrderProductsSlice } from "../helpers/orderProducts"
import { AppModal } from "../ui"
import { OrderProductsListContent } from "./OrderProductsList"

interface OrderItemsModalProps {
  opened: boolean
  onClose: () => void
  title: string
  slices: OrderProductsSlice[]
}

export function OrderItemsModal({ opened, onClose, title, slices }: OrderItemsModalProps) {
  return (
    <AppModal
      opened={opened}
      onClose={onClose}
      title={title}
    >
      <OrderProductsListContent slices={slices} onDarkBackground />
    </AppModal>
  )
}