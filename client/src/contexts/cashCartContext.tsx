import { Dispatch, ReactNode, SetStateAction, createContext, useState } from "react"
import OrderItemRow from "../models/OrderItemRow"

interface CashCartContextValue {
  orderAmount: number
  orderItemList: OrderItemRow[]
  setOrderAmount: Dispatch<SetStateAction<number>>
  setOrderItemList: Dispatch<SetStateAction<OrderItemRow[]>>
}

export const CashCartContext = createContext<CashCartContextValue>({
  orderAmount: 0,
  orderItemList: [],
  setOrderAmount: () => {},
  setOrderItemList: () => {},
})

export function CashCartProvider({ children }: { children: ReactNode }) {
  const [orderAmount, setOrderAmount] = useState(0)
  const [orderItemList, setOrderItemList] = useState<OrderItemRow[]>([])

  return (
    <CashCartContext.Provider value={{ orderAmount, orderItemList, setOrderAmount, setOrderItemList }}>
      {children}
    </CashCartContext.Provider>
  )
}
