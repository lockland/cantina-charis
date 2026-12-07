import { Accordion, ActionIcon, Badge, Box, Divider, Flex, Group, Menu, Stack, Text } from "@mantine/core"
import { MenuDotsIcon } from "../../orders/MenuDotsIcon"
import { applyCustomerCredit, getDebits, payDebits, zeroCustomerCredit } from "../../../hooks/useAPI"
import { showNotification } from "../../../ui"
import { useCallback, useEffect, useState, type MouseEvent } from "react"
import Debit, { DebitType } from "../../../models/Debit"
import { DebitOrderType } from "../../../models/DebitOrder"
import { ConfirmActionModal } from "../../ConfirmActionModal"
import { SettleAmountModal } from "../../SettleAmountModal"
import DecimalFormatter from "../../../helpers/Decimal"

function Debits() {
  const [debits, setDebits] = useState<Debit[]>([])
  const [busyId, setBusyId] = useState<number | null>(null)

  const loadDebits = useCallback(async () => {
    try {
      const response = await getDebits()
      const records = Array.isArray(response) ? response as DebitType[] : []
      setDebits(records.map((debitData) => Debit.buildFromData(debitData)))
    } catch (error) {
      setDebits([])
      showNotification({
        title: "Não foi possível carregar Em Aberto",
        message: error instanceof Error ? error.message : "Tente recarregar a página.",
        color: "red",
      })
    }
  }, [])

  useEffect(() => {
    void loadDebits()
  }, [loadDebits])

  const updateRow = (debitData: DebitType) => {
    const row = Debit.buildFromData(debitData)
    if (row.total <= 0 && row.credit <= 0) {
      setDebits((current) => current.filter((debit) => debit.customer.id !== row.customer.id))
      return
    }
    setDebits((current) => current.map((debit) => (
      debit.customer.id === row.customer.id ? row : debit
    )))
  }

  if (debits.length === 0) {
    return <Text size="md">Ninguém com débito em aberto. Clientes só com crédito também aparecem aqui.</Text>
  }

  return (
    <Accordion
      variant="separated"
      styles={{
        label: {
          overflow: "visible",
          whiteSpace: "normal",
          width: "100%",
        },
        control: {
          alignItems: "center",
        },
      }}
    >
      {debits.map((debit) => (
        <Accordion.Item key={debit.customer.id} value={debit.customer.id.toString()}>
          <Box sx={{ position: "relative" }}>
            <Accordion.Control>
              <Flex
                justify="space-between"
                align="center"
                gap="md"
                wrap="wrap"
                style={{ width: "100%", paddingRight: "2.25rem" }}
              >
                <Group spacing="sm" align="center" noWrap sx={{ flex: "1 1 auto", minWidth: 0 }}>
                  <Text size="md" fw={600} sx={{ flexShrink: 1, minWidth: 0 }}>
                    {debit.customer.name}
                  </Text>
                  {debit.credit > 0 ? <CreditBalanceBadge amount={debit.credit} /> : null}
                </Group>
                <Text size="md" fw={700} sx={{ marginRight: "3.25rem" }}>
                  {debit.total > 0 ? `TOTAL: ${debit.getFormattedTotal()}` : "Sem débito em aberto"}
                </Text>
              </Flex>
            </Accordion.Control>
            <Box
              sx={{
                position: "absolute",
                right: "2.25rem",
                top: "50%",
                transform: "translateY(-50%)",
                zIndex: 2,
                display: "flex",
                alignItems: "center",
                paddingLeft: "var(--mantine-spacing-sm)",
              }}
            >
              <DebitSettleMenu
                debit={debit}
                busy={busyId === debit.customer.id}
                onBusy={() => setBusyId(debit.customer.id)}
                onIdle={() => setBusyId(null)}
                onPay={(amount) => payDebits(debit.customer.id, amount).then((data) => updateRow(data as DebitType))}
                onUseCredit={async (amount) => {
                  await applyCustomerCredit(debit.customer.id, amount)
                  await loadDebits()
                }}
                onZeroCredit={async () => {
                  await zeroCustomerCredit(debit.customer.id)
                  await loadDebits()
                }}
              />
            </Box>
          </Box>
          <Accordion.Panel>
            <Stack spacing="sm">
              {debit.orders.length === 0 ? (
                <Text size="md">Nenhum pedido em aberto.</Text>
              ) : (
                debit.orders.map((order: DebitOrderType, index: number) => (
                  <Box key={`${order.event_name}-${order.order_date}-${index}`}>
                    <Divider mb="sm" color="rgba(240, 248, 255, 0.2)" />
                    <Text size="md"><b>Evento: </b>{order.event_name}</Text>
                    <Text size="md"><b>Data: </b>{order.getFormattedCreatedAt()}</Text>
                    <Text size="md"><b>Total: </b>{order.getFormattedOrderAmount()}</Text>
                    <Text size="md"><b>Valor pago: </b>{order.getFormattedPaidValue()}</Text>
                    <Text size="md"><b>Valor remanescente: </b>{order.getFormattedDebitValue()}</Text>
                  </Box>
                ))
              )}
            </Stack>
          </Accordion.Panel>
        </Accordion.Item>
      ))}
    </Accordion>
  )
}

function CreditBalanceBadge({ amount }: { amount: number }) {
  return (
    <Badge
      size="lg"
      variant="filled"
      sx={{
        flexShrink: 0,
        backgroundColor: "var(--orders-card-teal-title-color)",
        color: "var(--orders-card-paid-ink)",
        border: "1px solid rgba(0, 0, 0, 0.12)",
        textTransform: "none",
        fontWeight: 700,
        fontSize: "0.95rem",
        letterSpacing: 0,
        height: "auto",
        padding: "6px 10px",
      }}
    >
      Crédito {DecimalFormatter.format(amount)}
    </Badge>
  )
}

/** Evita que o clique de fechar o menu dispare o Accordion.Control por baixo. */
function runAfterMenuCloses(action: () => void, event: MouseEvent) {
  event.preventDefault()
  event.stopPropagation()
  window.setTimeout(action, 0)
}

type SettleMode = "pay" | "credit" | "zero" | null

function DebitSettleMenu({
  debit,
  busy,
  onBusy,
  onIdle,
  onPay,
  onUseCredit,
  onZeroCredit,
}: {
  debit: Debit
  busy: boolean
  onBusy: () => void
  onIdle: () => void
  onPay: (amount: number) => Promise<unknown>
  onUseCredit: (amount: number) => Promise<void>
  onZeroCredit: () => Promise<void>
}) {
  const [mode, setMode] = useState<SettleMode>(null)
  const [payAmount, setPayAmount] = useState<number | "">(debit.total)
  const [creditAmount, setCreditAmount] = useState<number | "">("")

  useEffect(() => {
    setPayAmount(debit.total)
    const max = Math.min(debit.total, debit.credit)
    setCreditAmount(debit.credit > 0 && max > 0 ? max : "")
  }, [debit.total, debit.credit])

  const closeModal = () => {
    if (!busy) {
      setMode(null)
    }
  }

  const openPay = () => {
    setPayAmount(debit.total)
    setMode("pay")
  }

  const openCredit = () => {
    const max = Math.min(debit.total, debit.credit)
    setCreditAmount(max > 0 ? max : "")
    setMode("credit")
  }

  const run = async (action: () => Promise<unknown>) => {
    onBusy()
    try {
      await action()
      setMode(null)
    } catch (error) {
      showNotification({
        title: "Falha",
        message: error instanceof Error ? error.message : "Não foi possível concluir.",
        color: "red",
      })
    } finally {
      onIdle()
    }
  }

  const pay = typeof payAmount === "number" ? payAmount : Number.NaN
  const credit = typeof creditAmount === "number" ? creditAmount : Number.NaN
  const canPayDebit = debit.total > 0
  const canUseCredit = debit.total > 0 && debit.credit > 0
  const canZeroCredit = debit.credit > 0

  if (!canPayDebit && !canUseCredit && !canZeroCredit) {
    return null
  }

  return (
    <>
      <Menu shadow="md" width={220} position="bottom-end" withinPortal>
        <Menu.Target>
          <ActionIcon
            variant="transparent"
            size="lg"
            radius="md"
            aria-label="Ações de quitação"
            aria-haspopup="menu"
            styles={{
              root: {
                color: "var(--main-color)",
                "&:hover": { backgroundColor: "rgba(255, 255, 255, 0.08)" },
              },
            }}
          >
            <MenuDotsIcon />
          </ActionIcon>
        </Menu.Target>
        <Menu.Dropdown>
          {canPayDebit ? (
            <Menu.Item onClick={(event) => runAfterMenuCloses(openPay, event)}>
              Quitar débito
            </Menu.Item>
          ) : null}
          {canUseCredit ? (
            <Menu.Item onClick={(event) => runAfterMenuCloses(openCredit, event)}>
              Quitar com crédito
            </Menu.Item>
          ) : null}
          {canZeroCredit ? (
            <Menu.Item
              color="red"
              onClick={(event) => runAfterMenuCloses(() => setMode("zero"), event)}
            >
              Zerar crédito
            </Menu.Item>
          ) : null}
        </Menu.Dropdown>
      </Menu>

      <SettleAmountModal
        opened={mode === "pay"}
        title="Quitar débito"
        confirmLabel="Confirmar"
        customerName={debit.customer.name}
        amount={payAmount}
        loading={busy}
        onAmountChange={setPayAmount}
        onClose={closeModal}
        onConfirm={() => void run(() => onPay(pay))}
      />

      <SettleAmountModal
        opened={mode === "credit"}
        title="Quitar com crédito"
        confirmLabel="Confirmar"
        customerName={debit.customer.name}
        amount={creditAmount}
        max={debit.credit}
        loading={busy}
        onAmountChange={setCreditAmount}
        onClose={closeModal}
        onConfirm={() => void run(() => onUseCredit(credit))}
      />

      <ConfirmActionModal
        opened={mode === "zero"}
        title="Zerar crédito"
        customerName={debit.customer.name}
        loading={busy}
        onClose={closeModal}
        onConfirm={() => void run(() => onZeroCredit())}
      >
        <Text size="sm" c="var(--main-color)">
          O saldo de crédito ({DecimalFormatter.format(debit.credit)}) será zerado.
          Essa ação não quita débitos em aberto.
        </Text>
      </ConfirmActionModal>
    </>
  )
}

export default Debits