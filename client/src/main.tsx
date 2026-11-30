import React from 'react'
import ReactDOM from 'react-dom/client'
import App from './App.tsx'
import './index.css'
import 'dayjs/locale/pt-br'
import { CashCartProvider } from './contexts/cashCartContext.tsx'
import { SessionProvider } from './contexts/sessionContext.tsx'
import { AppMantineProvider } from './mantine'

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <AppMantineProvider>
      <SessionProvider>
        <CashCartProvider>
          <App />
        </CashCartProvider>
      </SessionProvider>
    </AppMantineProvider>
  </React.StrictMode>,
)
