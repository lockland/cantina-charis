import { Flex, Table, Title, useMantineTheme } from "@mantine/core"
import ReportEntry from "../../../models/ReportEntry"
import ReportTablePagination from "./ReportTablePagination"

interface ReportSummariesTabProps {
  summaryRows: ReportEntry[]
  totalLiquidFundsLabel: string
  totalCount: number
  page: number
  pageSize: number
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export default function ReportSummariesTab({
  summaryRows,
  totalLiquidFundsLabel,
  totalCount,
  page,
  pageSize,
  onPageChange,
  onPageSizeChange,
}: ReportSummariesTabProps) {
  const theme = useMantineTheme()
  return (
    <>
      <Flex direction="column" align="center" mb="md">
        <Title>Sumário dos eventos cadastrados</Title>
        <Title order={2}>Valor apurado até o momento: {totalLiquidFundsLabel}</Title>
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
          {summaryRows.map((event: ReportEntry) => (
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
      <ReportTablePagination
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        itemLabel="eventos"
        onPageChange={onPageChange}
        onPageSizeChange={onPageSizeChange}
      />
    </>
  )
}