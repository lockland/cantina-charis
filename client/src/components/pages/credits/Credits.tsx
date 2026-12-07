import { Accordion, Box, Button, Divider, Flex, Space, Stack, Text, Title } from "@mantine/core"
import { useCallback, useEffect, useState } from "react"
import { AppSelect, CurrencyNumberInput, showNotification } from "../../../ui"
import { applyCustomerCredit, getCredits, getCustomerNames, grantCustomerCredit } from "../../../hooks/useAPI"
import { useSession } from "../../../hooks/useSession"
import { buildReportCustomerNamesList } from "../../../helpers/SelectLists"
import { CustomerNamesOptionType, CustomerType } from "../../../models/Customer"
import DecimalFormatter from "../../../helpers/Decimal"
import {
  ConsumedPaidCredit,
  ConsumedUnpaidCredit,
  ConsumedUnpaidOrder,
  CreditLists,
  UnusedCredit,
  creditListsFromData,
  emptyCreditLists,
} from "../../../models/CreditLists"

function Credits() {
  const { openEvent, openEventHydrated } = useSession()
  const cashOpen = openEventHydrated && openEvent.event_id > 0
  const [credits, setCredits] = useState<CreditLists>(emptyCreditLists())
  const [customers, setCustomers] = useState<CustomerNamesOptionType[]>([])
  const [customerId, setCustomerId] = useState<string | null>(null)
  const [amount, setAmount] = useState<number | "">("")
  const [loadError, setLoadError] = useState<string | null>(null)

  const loadCredits = useCallback(async () => {
    try {
      const response = await getCredits()
      setCredits(creditListsFromData(response))
      setLoadError(null)
    } catch (error) {
      setLoadError(error instanceof Error ? error.message : "Não foi possível carregar o crédito.")
    }
  }, [])

  useEffect(() => {
    void loadCredits()
    getCustomerNames()
      .then((response: CustomerType[]) => setCustomers(buildReportCustomerNamesList(response)))
      .catch(() => setCustomers([]))
  }, [loadCredits])

  const handleGrant = async () => {
    const grantedAmount = typeof amount === "number" ? amount : Number.NaN
    if (!cashOpen || !customerId || !Number.isFinite(grantedAmount) || grantedAmount <= 0) {
      return
    }
    try {
      await grantCustomerCredit(Number(customerId), grantedAmount)
      setCustomerId(null)
      setAmount("")
      await loadCredits()
    } catch (error) {
      showNotification({
        title: "Falha ao lançar crédito",
        message: error instanceof Error ? error.message : "Não foi possível lançar o crédito.",
        color: "red",
      })
    }
  }

  const handleUse = async (id: number) => {
    const resp = prompt("Digite o valor do crédito que será usado nos pedidos em aberto")
    if (!resp) return

    const usedAmount = parseFloat(resp.replace(",", "."))
    if (!Number.isFinite(usedAmount) || usedAmount <= 0) {
      showNotification({
        title: "Valor inválido",
        message: "Digite um valor maior que zero para usar o crédito.",
        color: "red",
      })
      return
    }

    try {
      await applyCustomerCredit(id, usedAmount)
      await loadCredits()
    } catch (error) {
      showNotification({
        title: "Falha ao usar crédito",
        message: error instanceof Error ? error.message : "Não foi possível usar o crédito.",
        color: "red",
      })
    }
  }

  const grantAmount = typeof amount === "number" ? amount : 0
  const canGrant = cashOpen && Boolean(customerId) && grantAmount > 0

  return (
    <Stack>
      <Title>Crédito</Title>
      <Box maw={480}>
        <AppSelect
          size="md"
          data={customers}
          searchable
          label="Selecione o cliente"
          placeholder="Digite o nome do cliente"
          value={customerId}
          onChange={setCustomerId}
        />
        <Space mt="md" />
        <CurrencyNumberInput
          size="md"
          label="Valor do crédito"
          value={amount}
          onChange={setAmount}
          min={0}
        />
        <Space mt="md" />
        {openEventHydrated && !cashOpen ? <Text mb="sm">Abra o caixa para lançar crédito.</Text> : null}
        <Button onClick={() => void handleGrant()} disabled={!canGrant}>Lançar crédito</Button>
      </Box>

      {loadError ? <Text color="red">{loadError}</Text> : null}

      <Title order={2}>Sem consumo</Title>
      <UnusedList rows={credits.unused} />

      <Title order={2}>Consumiu e já pagou</Title>
      <PaidList rows={credits.consumedPaid} />

      <Title order={2}>Consumiu e não pagou</Title>
      <UnpaidList rows={credits.consumedUnpaid} onUse={(id) => void handleUse(id)} />
    </Stack>
  )
}

function UnusedList({ rows }: { rows: UnusedCredit[] }) {
  if (rows.length === 0) {
    return <Text>Nenhum cliente com crédito sem consumo.</Text>
  }
  return (
    <Stack spacing="xs">
      {rows.map((row) => (
        <Flex key={row.customer.id} justify="space-between">
          <Text>{row.customer.name}</Text>
          <Text><b>SALDO: </b>{DecimalFormatter.format(row.unusedCredit)}</Text>
        </Flex>
      ))}
    </Stack>
  )
}

function PaidList({ rows }: { rows: ConsumedPaidCredit[] }) {
  if (rows.length === 0) {
    return <Text>Nenhum pedido quitado com crédito.</Text>
  }
  return (
    <Stack spacing="sm">
      {rows.map((row) => (
        <Box key={row.orderId}>
          <Text><b>Cliente: </b>{row.customer.name}</Text>
          <Text><b>Evento: </b>{row.eventName}</Text>
          <Text><b>Total: </b>{DecimalFormatter.format(row.orderAmount)}</Text>
          <Text><b>Saído do crédito: </b>{DecimalFormatter.format(row.paidByCredit)}</Text>
        </Box>
      ))}
    </Stack>
  )
}

function UnpaidList({ rows, onUse }: { rows: ConsumedUnpaidCredit[]; onUse: (customerId: number) => void }) {
  if (rows.length === 0) {
    return <Text>Nenhum cliente com crédito e pedido em aberto.</Text>
  }
  return (
    <Accordion variant="separated">
      {rows.map((row) => (
        <Accordion.Item key={row.customer.id} value={row.customer.id.toString()}>
          <Accordion.Control>
            <Flex justify="space-between" align="center">
              <Text>{row.customer.name}</Text>
              <Text><b>CRÉDITO: </b>{DecimalFormatter.format(row.unusedCredit)}</Text>
            </Flex>
          </Accordion.Control>
          <Accordion.Panel>
            <GroupUse row={row} onUse={onUse} />
            {row.orders.map((order) => (
              <UnpaidOrder key={order.orderId} order={order} />
            ))}
          </Accordion.Panel>
        </Accordion.Item>
      ))}
    </Accordion>
  )
}

function GroupUse({ row, onUse }: { row: ConsumedUnpaidCredit; onUse: (customerId: number) => void }) {
  return (
    <Flex justify="flex-end">
      <Button onClick={() => onUse(row.customer.id)} disabled={row.unusedCredit <= 0}>
        Usar crédito
      </Button>
    </Flex>
  )
}

function UnpaidOrder({ order }: { order: ConsumedUnpaidOrder }) {
  const remaining = order.orderAmount - order.paidValue
  return (
    <Box>
      <Divider mb={20} mt={20} />
      <Text><b>Evento: </b>{order.eventName}</Text>
      <Text><b>Data: </b>{order.orderDate.toLocaleString("pt-BR")}</Text>
      <Text><b>Total: </b>{DecimalFormatter.format(order.orderAmount)}</Text>
      <Text><b>Valor pago: </b>{DecimalFormatter.format(order.paidValue)}</Text>
      <Text><b>Valor remanescente: </b>{DecimalFormatter.format(remaining)}</Text>
    </Box>
  )
}

export default Credits
