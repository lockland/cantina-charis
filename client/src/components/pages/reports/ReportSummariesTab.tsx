import { useEffect, useMemo, useState } from "react"
import { Flex, Group, Pagination, Select, Table, Text, Title, useMantineTheme } from "@mantine/core"
import ReportEntry from "../../../models/ReportEntry"
import ReportEntries from "../../../models/ReportsEntries"

const DEFAULT_EVENTS_PER_PAGE = 10
const EVENTS_PER_PAGE_OPTIONS = ["10", "25", "50"].map((value) => ({ value, label: value }))

interface ReportSummariesTabProps {
  summaryRows: ReportEntries
}

export default function ReportSummariesTab({ summaryRows }: ReportSummariesTabProps) {
  const theme = useMantineTheme()
  const [activePage, setActivePage] = useState(1)
  const [eventsPerPage, setEventsPerPage] = useState(DEFAULT_EVENTS_PER_PAGE)

  const totalEvents = summaryRows.length
  const totalPages = Math.max(1, Math.ceil(totalEvents / eventsPerPage))

  useEffect(() => {
    if (activePage > totalPages) {
      setActivePage(totalPages)
    }
  }, [activePage, totalPages])

  const paginatedEvents = useMemo(() => {
    const startIndex = (activePage - 1) * eventsPerPage
    return summaryRows.slice(startIndex, startIndex + eventsPerPage)
  }, [summaryRows, activePage, eventsPerPage])

  const firstVisibleEventIndex = totalEvents === 0 ? 0 : (activePage - 1) * eventsPerPage + 1
  const lastVisibleEventIndex = Math.min(activePage * eventsPerPage, totalEvents)

  function handleEventsPerPageChange(value: string | null) {
    if (!value) {
      return
    }
    setEventsPerPage(Number(value))
    setActivePage(1)
  }

  return (
    <>
      <Flex direction="column" align="center" mb="md">
        <Title>Sumário dos eventos cadastrados</Title>
        <Title order={2}>Valor apurado até o momento: {summaryRows.getFormattedLiquidFounds()}</Title>
      </Flex>
      <Table
        bg={theme.other?.secondaryBackground as string}
        striped
        withColumnBorders
        withBorder
      >
        <thead>
          <tr>
            <th>EVENTO</th>
            <th>ABERTURA DO CAIXA</th>
            <th>DATA DO EVENTO</th>
            <th>ENTRADAS</th>
            <th>DESPESAS</th>
            <th>EM ABERTO</th>
            <th>TOTAL BRUTO</th>
            <th>TOTAL LÍQUIDO</th>
          </tr>
        </thead>
        <tbody>
          {paginatedEvents.map((event: ReportEntry) => (
            <tr key={event.event_id}>
              <td>{event.event_name}</td>
              <td>{event.getFormattedOpenAmount()}</td>
              <td>{event.getFormattedCreatedAt()}</td>
              <td>{event.getFormattedIncoming()}</td>
              <td>{event.getFormattedOutgoing()}</td>
              <td>{event.getFormattedDebits()}</td>
              <td>{event.getFormattedBalance()}</td>
              <td>{event.getFormattedLiquidFunds()}</td>
            </tr>
          ))}
        </tbody>
      </Table>
      {totalEvents > 0 && (
        <Group position="apart" mt="md">
          <Text size="sm" color="dimmed">
            Exibindo {firstVisibleEventIndex}–{lastVisibleEventIndex} de {totalEvents} eventos
          </Text>
          <Group spacing="md">
            <Select
              aria-label="Eventos por página"
              data={EVENTS_PER_PAGE_OPTIONS}
              value={String(eventsPerPage)}
              onChange={handleEventsPerPageChange}
              w={80}
            />
            {totalPages > 1 && (
              <Pagination value={activePage} onChange={setActivePage} total={totalPages} />
            )}
          </Group>
        </Group>
      )}
    </>
  )
}
