import { useContext } from "react"
import { SessionContext } from "../contexts/sessionContext"

export function useSession() {
  return useContext(SessionContext)
}
