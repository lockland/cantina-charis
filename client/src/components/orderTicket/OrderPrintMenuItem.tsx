import { Menu } from "@mantine/core"
import { useMemo } from "react"
import { buildOrderTicket } from "../../helpers/orderTicket"
import type { OrderProductsSlice } from "../../helpers/orderProducts"
import { runOrderTicketPrint } from "../../helpers/runOrderTicketPrint"
import { usePrintSettings } from "../../hooks/usePrintSettings"

interface OrderPrintMenuItemProps {
  customerName: string
  orders: OrderProductsSlice[]
  totalAmount: number
}

export function OrderPrintMenuItem({ customerName, orders, totalAmount }: OrderPrintMenuItemProps) {
  const { settings } = usePrintSettings()
  const ticket = useMemo(
    () => buildOrderTicket(customerName, orders, totalAmount),
    [customerName, orders, totalAmount],
  )

  return (
    <Menu.Item onClick={() => void runOrderTicketPrint(ticket, settings)}>Imprimir</Menu.Item>
  )
}