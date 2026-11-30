import { useContext } from "react"
import { CashCartContext } from "../contexts/cashCartContext"

export function useCashCart() {
  return useContext(CashCartContext)
}
