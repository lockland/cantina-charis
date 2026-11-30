import { ReactNode, createContext, useState } from "react"
import Event from "../models/Event"

interface SessionContextValue {
  homePage: string
  role: string
  openEvent: Event
  openEventHydrated: boolean
  setHomePage: (value: string) => void
  setRole: (value: string) => void
  setOpenEvent: (value: Event) => void
  setOpenEventHydrated: (value: boolean) => void
}

export const SessionContext = createContext<SessionContextValue>({
  homePage: "",
  role: "",
  openEvent: new Event(),
  openEventHydrated: false,
  setHomePage: () => {},
  setRole: () => {},
  setOpenEvent: () => {},
  setOpenEventHydrated: () => {},
})

export function SessionProvider({ children }: { children: ReactNode }) {
  const [homePage, setHomePage] = useState("")
  const [role, setRole] = useState("")
  const [openEvent, setOpenEvent] = useState<Event>(() => new Event())
  const [openEventHydrated, setOpenEventHydrated] = useState(false)

  return (
    <SessionContext.Provider
      value={{
        homePage,
        role,
        openEvent,
        openEventHydrated,
        setHomePage,
        setRole,
        setOpenEvent,
        setOpenEventHydrated,
      }}
    >
      {children}
    </SessionContext.Provider>
  )
}
