import { lazy, Suspense, useEffect } from 'react'
import { BrowserRouter, Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom'

import NavBar from "./components/navbar/NavBar";
import { Container, Space } from '@mantine/core';
import { useSession } from "./hooks/useSession"
import { getAuthMe, getOpenEvent } from './hooks/useAPI';
import Event from './models/Event';

const Products = lazy(() => import("./components/pages/products/Products"));
const Orders = lazy(() => import('./components/pages/orders/Orders'));
const ReportsLayout = lazy(() => import('./components/pages/reports/ReportsLayout'));
const ReportsIndex = lazy(() => import('./components/pages/reports/ReportsIndex'));
const ReportSummaryPage = lazy(() => import('./components/pages/reports/ReportSummaryPage'));
const ReportBalancePage = lazy(() => import('./components/pages/reports/ReportBalancePage'));
const ReportConsumptionByCustomerPage = lazy(() => import('./components/pages/reports/ReportPaymentsByCustomerPage'));
const ReportSoldProductsPage = lazy(() => import('./components/pages/reports/ReportSoldProductsPage'));
const ReportOutgoingsPage = lazy(() => import('./components/pages/reports/ReportOutgoingsPage'));
const Debits = lazy(() => import('./components/pages/debits/Debits'));
const Home = lazy(() => import('./components/pages/home/Home'));
const Settings = lazy(() => import('./components/pages/settings/Settings'));

function ViewerRouteGuard({ children }: { children: React.ReactNode }) {
  const { role } = useSession()
  const location = useLocation()
  const navigate = useNavigate()
  useEffect(() => {
    if (role === 'viewer' && location.pathname !== '/orders') {
      navigate('/orders', { replace: true })
    }
  }, [role, location.pathname, navigate])
  if (role === 'viewer' && location.pathname !== '/orders') {
    return null
  }
  return <>{children}</>
}

function App() {
  const { setHomePage, setRole, setOpenEvent, setOpenEventHydrated } = useSession()

  useEffect(() => {
    getAuthMe()
      .then((data) => setRole(data.role))
      .catch(() => { })
  }, [setRole])

  useEffect(() => {
    getOpenEvent().then((event: Event) => {
      const page = (event.event_id > 0) ? "cashpage" : "initial"
      setOpenEvent(event)
      setOpenEventHydrated(true)
      setHomePage(page)
    })
  }, [setHomePage, setOpenEvent, setOpenEventHydrated])

  const maw = "100vw"

  return (

    <BrowserRouter>
      <Container maw="110vw" bg="var(--generic-blue)" style={{
        boxShadow: "0 2px 4px 0 rgba(0, 0, 0, .3)",
      }} >
        <NavBar maw={maw} />
      </Container>
      <Space h="md" />
      <Container maw={maw}>
        <Suspense fallback={null}>
          <ViewerRouteGuard>
            <Routes>
              <Route path="/" element={<Home />} />
              <Route path="/products" element={<Products />} />
              <Route path="/orders" element={<Orders />} />
              <Route path="/reports" element={<ReportsLayout />}>
                <Route index element={<ReportsIndex />} />
                <Route path="summary" element={<ReportSummaryPage />} />
                <Route path="balance" element={<ReportBalancePage />} />
                <Route path="consumption-by-customer" element={<ReportConsumptionByCustomerPage />} />
                <Route path="sold-products" element={<ReportSoldProductsPage />} />
                <Route path="outgoings" element={<ReportOutgoingsPage />} />
              </Route>
              <Route path="/customers-debits" element={<Debits />} />
              <Route path="/customers-credits" element={<Navigate to="/customers-debits" replace />} />
              <Route path="/settings" element={<Settings />} />
            </Routes>
          </ViewerRouteGuard>
        </Suspense>
      </Container>
    </BrowserRouter>
  )
}
export default App
