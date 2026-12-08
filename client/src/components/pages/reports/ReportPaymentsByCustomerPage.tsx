import { useCallback, useEffect, useState } from "react"
import { getCustomerNames, getCustomerConsumption } from "../../../hooks/useAPI"
import { CustomerNamesOptionType, CustomerType } from "../../../models/Customer"
import { buildReportCustomerNamesList } from "../../../helpers/SelectLists"
import CustomerConsumption from "../../../models/CustomerPayment"
import { DEFAULT_REPORT_PAGE_SIZE, type PaginatedReport } from "../../../types/reportPagination"
import ReportConsumptionByCustomerTab from "./ReportPaymentsByCustomerTab"
import { ReportPageFrame } from "./ReportPageFrame"

export default function ReportConsumptionByCustomerPage() {
  const [customerNames, setCustomerNames] = useState<CustomerNamesOptionType[]>([])
  const [consumptionByCustomer, setConsumptionByCustomer] = useState<CustomerConsumption[]>([])
  const [selectedCustomerId, setSelectedCustomerId] = useState<string | null>(null)
  const [totalCount, setTotalCount] = useState(0)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(DEFAULT_REPORT_PAGE_SIZE)
  const [loadingCustomers, setLoadingCustomers] = useState(true)
  const [loadingConsumption, setLoadingConsumption] = useState(false)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    setLoadingCustomers(true)
    setError(null)
    getCustomerNames()
      .then((response: CustomerType[]) => {
        setCustomerNames(buildReportCustomerNamesList(response))
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Erro ao carregar"))
      .finally(() => setLoadingCustomers(false))
  }, [])

  const loadConsumption = useCallback(async (customerId: string, activePage: number, activePageSize: number) => {
    setLoadingConsumption(true)
    setError(null)
    try {
      const response = (await getCustomerConsumption(customerId, activePage, activePageSize)) as PaginatedReport<unknown>
      const items = Array.isArray(response.items) ? response.items : []
      setConsumptionByCustomer(items.map((entryData) => CustomerConsumption.buildFromData(entryData as CustomerConsumption)))
      setTotalCount(Number(response.total_count) || 0)
    } catch (err) {
      setError(err instanceof Error ? err.message : "Erro ao carregar consumo")
      setConsumptionByCustomer([])
      setTotalCount(0)
    } finally {
      setLoadingConsumption(false)
    }
  }, [])

  useEffect(() => {
    if (!selectedCustomerId) {
      setConsumptionByCustomer([])
      setTotalCount(0)
      return
    }
    loadConsumption(selectedCustomerId, page, pageSize)
  }, [selectedCustomerId, page, pageSize, loadConsumption])

  function handleCustomerChange(customerId: string | null) {
    setSelectedCustomerId(customerId)
    setPage(1)
  }

  function handlePageSizeChange(nextPageSize: number) {
    setPageSize(nextPageSize)
    setPage(1)
  }

  const loading = loadingCustomers || loadingConsumption

  return (
    <ReportPageFrame loading={loading} error={error} keepContent>
      <ReportConsumptionByCustomerTab
        customerNames={customerNames}
        selectedCustomerId={selectedCustomerId}
        consumptionByCustomer={consumptionByCustomer}
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        onCustomerChange={handleCustomerChange}
        onPageChange={setPage}
        onPageSizeChange={handlePageSizeChange}
      />
    </ReportPageFrame>
  )
}