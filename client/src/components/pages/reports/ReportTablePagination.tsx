import { Group, Pagination, Select, Text } from "@mantine/core"
import { REPORT_PAGE_SIZE_OPTIONS } from "../../../types/reportPagination"

interface ReportTablePaginationProps {
  totalCount: number
  page: number
  pageSize: number
  itemLabel: string
  onPageChange: (page: number) => void
  onPageSizeChange: (pageSize: number) => void
}

export default function ReportTablePagination({
  totalCount,
  page,
  pageSize,
  itemLabel,
  onPageChange,
  onPageSizeChange,
}: ReportTablePaginationProps) {
  if (totalCount === 0) {
    return null
  }

  const totalPages = Math.max(1, Math.ceil(totalCount / pageSize))
  const firstVisibleIndex = (page - 1) * pageSize + 1
  const lastVisibleIndex = Math.min(page * pageSize, totalCount)
  const pageSizeOptions = REPORT_PAGE_SIZE_OPTIONS.map((value) => ({ value, label: value }))

  function handlePageSizeChange(value: string | null) {
    if (!value) {
      return
    }
    onPageSizeChange(Number(value))
  }

  return (
    <Group position="apart" mt="md">
      <Text size="sm" color="dimmed">
        Exibindo {firstVisibleIndex}–{lastVisibleIndex} de {totalCount} {itemLabel}
      </Text>
      <Group spacing="md">
        <Select
          aria-label={`${itemLabel} por página`}
          data={pageSizeOptions}
          value={String(pageSize)}
          onChange={handlePageSizeChange}
          w={80}
        />
        {totalPages > 1 && <Pagination value={page} onChange={onPageChange} total={totalPages} />}
      </Group>
    </Group>
  )
}