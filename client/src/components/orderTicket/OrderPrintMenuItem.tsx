import { Menu } from "@mantine/core"
import { useMemo } from "react"
import { createPortal } from "react-dom"
import { buildOrderTicket } from "../../helpers/orderTicket"
import type { OrderProductsSlice } from "../../helpers/orderProducts"
import { useBrowserPrint } from "../../hooks/useBrowserPrint"
import { OrderTicketPrint } from "./OrderTicketPrint"

interface OrderPrintMenuItemProps {
  customerName: string
  orders: OrderProductsSlice[]
  totalAmount: number
}

export function OrderPrintMenuItem({ customerName, orders, totalAmount }: OrderPrintMenuItemProps) {
  const { isPrinting, requestPrint } = useBrowserPrint()
  const ticket = useMemo(
    () => buildOrderTicket(customerName, orders, totalAmount),
    [customerName, orders, totalAmount],
  )

  return (
    <>
      <Menu.Item onClick={requestPrint}>Imprimir</Menu.Item>
      {createPortal(<OrderTicketPrint ticket={ticket} active={isPrinting} />, document.body)}
    </>
  )
}
