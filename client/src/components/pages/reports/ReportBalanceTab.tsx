import { Center, Table, Title, useMantineTheme } from "@mantine/core"
import DailyBalanceEntry from "../../../models/DailyBalance"
import ReportTablePagination from "./ReportTablePagination"

interface ReportBalanceTabProps {
  balance: DailyBalanceEntry[]
  totalCount: number
  page: number
  pageSize: number
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export default function ReportBalanceTab({
  balance,
  totalCount,
  page,
  pageSize,
  onPageChange,
  onPageSizeChange,
}: ReportBalanceTabProps) {
  const theme = useMantineTheme()
  return (
    <>
      <Center>
        <Title>Balanço dos últimos 7 dias</Title>
      </Center>
      <Table
        bg={theme.other?.secondaryBackground as string}
        striped
        withColumnBorders
        withBorder
      >
        <thead>
          <tr>
            <th>DATA</th>
            <th>ENTRADAS</th>
            <th>DESPESAS</th>
          </tr>
        </thead>
        <tbody>
          {balance.map((event: DailyBalanceEntry, index: number) => (
            <tr key={index}>
              <td>{event.getFormattedDate()}</td>
              <td>{event.getFormattedIncoming()}</td>
              <td>{event.getFormattedOutgoing()}</td>
            </tr>
          ))}
        </tbody>
      </Table>
      <ReportTablePagination
        totalCount={totalCount}
        page={page}
        pageSize={pageSize}
        itemLabel="dias"
        onPageChange={onPageChange}
        onPageSizeChange={onPageSizeChange}
      />
    </>
  )
}