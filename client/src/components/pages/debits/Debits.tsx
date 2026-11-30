import { Accordion, Box, Button, Divider, Flex, Group, Text } from "@mantine/core"
import { getDebits, payDebits } from "../../../hooks/useAPI"
import { showNotification } from "../../../ui"
import { useEffect, useState } from "react"
import Debit, { DebitType } from "../../../models/Debit"
import { DebitOrderType } from "../../../models/DebitOrder"

function Debits() {
  const [debits, setDebits] = useState<Debit[]>([])

  useEffect(() => {
    getDebits().then((response: unknown) => {
      const records = Array.isArray(response) ? response as DebitType[] : []
      setDebits(records.map((debitData) => Debit.buildFromData(debitData)))
    })
  }, [])

  const handleOnClick = async (id: number) => {
    const resp = prompt("💰 Digite o valor que será abatido do débito 💵")
    if (!resp) return

    const paidValue = parseFloat(resp.replace(",", "."))
    if (!Number.isFinite(paidValue)) {
      showNotification({
        title: "Valor inválido",
        message: "Digite um valor numérico para abater do débito.",
        color: "red",
      })
      return
    }

    const customerDebit = debits.filter((debit) => debit.customer.id == id)
    try {
      const debitData = await payDebits(id, paidValue) as DebitType
      if (paidValue < customerDebit[0].total) {
        setDebits(debits.map((debit) => (debit.customer.id != id) ? debit : Debit.buildFromData(debitData)))
      } else {
        setDebits(debits.filter((debit) => debit.customer.id != id))
      }
    } catch (error) {
      showNotification({
        title: "Falha ao quitar débito",
        message: error instanceof Error ? error.message : "Não foi possível quitar o débito.",
        color: "red",
      })
    }
  }

  const items = debits.map((debit) => (
    <Accordion.Item key={debit.customer.id} value={debit.customer.id.toString()}>
      <Accordion.Control>
        <Flex justify="space-between" align="center">
          <Text>{debit.customer.name}</Text>
          <Text><b>TOTAL: </b>{debit.getFormattedTotal()}</Text>
        </Flex>
      </Accordion.Control>
      <Accordion.Panel>
        <Group position="right">
          <Button onClick={() => void handleOnClick(debit.customer.id)}>Quitar débito</Button>
        </Group>
        {debit.orders.map((order: DebitOrderType, index: number) => (
          <Box key={index}>
            <Divider mb={20} mt={20} />
            <Text><b>Evento: </b>{order.event_name}</Text>
            <Text><b>Data: </b>{order.getFormattedCreatedAt()}</Text>
            <Text><b>Total: </b>{order.getFormattedOrderAmount()}</Text>
            <Text><b>Valor pago: </b>{order.getFormattedPaidValue()}</Text>
            <Text><b>Valor remanescente: </b>{order.getFormattedDebitValue()}</Text>
          </Box>
        ))}
      </Accordion.Panel>
    </Accordion.Item>
  ))

  return (
    <Accordion variant="separated">
      {items}
    </Accordion>
  )
}

export default Debits
