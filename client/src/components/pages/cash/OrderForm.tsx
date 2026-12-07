import { Box, Button } from "@mantine/core"
import OrderItemInputs from "./OrderItemInputs"
import ProductsTable from "./ProductsTable"
import SummaryCardList from "../../SummaryCardList"
import OrderItemRow from "../../../models/OrderItemRow"
import { FormProvider, useForm } from "../../../hooks/formContext"
import { useEffect, useState } from "react"
import { OrderFormValues } from "../../../models/Order"
import { createOrder } from "../../../hooks/useAPI"
import { useCashCart } from "../../../hooks/useCashCart"
import { checkoutChangeAmount } from "../../../helpers/buildCreateOrderBody"
import { moneyAmount } from "../../../helpers/money"
import { useSession } from "../../../hooks/useSession"
import { showNotification } from "../../../ui"
import { OrderCheckoutModal } from "./OrderCheckoutModal"

function OrderForm() {
  const [buttonDisabled, setButtonDisabled] = useState(true)
  const [cashSessionVersion, setCashSessionVersion] = useState(0)
  const [pendingOrder, setPendingOrder] = useState<OrderFormValues | null>(null)
  const [observation, setObservation] = useState("")
  const [takeAway, setTakeAway] = useState(false)
  const [leaveChangeAsCredit, setLeaveChangeAsCredit] = useState(false)
  const [submitting, setSubmitting] = useState(false)
  const { openEvent, openEventHydrated } = useSession()
  const { orderAmount, setOrderAmount, setOrderItemList } = useCashCart()

  const form = useForm({
    initialValues: {
      event_id: openEvent.event_id,
      customer_name: "",
      observation: "",
      customer_paid_value: "0",
      order_amount: "0",
      products: []
    },

    validate: {
      customer_name: (value: string) => (value.length > 0) ? null : "Selecione um cliente por favor!",
      products: (value: OrderItemRow[]) => (value.length > 0) ? null : "Adicione algum produto para continuar",
    },
  })

  useEffect(() => {
    if (openEventHydrated && openEvent.event_id > 0) {
      form.setFieldValue("event_id", openEvent.event_id)
    }
  }, [openEventHydrated, openEvent.event_id]) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    form.setFieldValue("order_amount", orderAmount)
  }, [orderAmount]) // eslint-disable-line react-hooks/exhaustive-deps

  const resetCheckout = () => {
    setPendingOrder(null)
    setObservation("")
    setTakeAway(false)
    setLeaveChangeAsCredit(false)
  }

  const handleOnSubmit = (values: OrderFormValues) => {
    const paid = moneyAmount(values.customer_paid_value)
    const total = moneyAmount(orderAmount)
    const change = checkoutChangeAmount(paid, total)
    setObservation("")
    setTakeAway(false)
    setLeaveChangeAsCredit(change > 0)
    setPendingOrder({
      ...values,
      order_amount: orderAmount,
      customer_paid_value: paid,
      products: [...values.products],
    })
  }

  const handleConfirmOrder = async () => {
    if (!pendingOrder || submitting) return

    setSubmitting(true)
    try {
      const change = checkoutChangeAmount(pendingOrder.customer_paid_value, pendingOrder.order_amount)
      const storeChangeAsCredit = change > 0 && leaveChangeAsCredit
      await createOrder({
        ...pendingOrder,
        observation,
        take_away: takeAway,
        leave_change_as_credit: storeChangeAsCredit,
      })
      setOrderAmount(0)
      setOrderItemList([])
      form.setValues({
        event_id: pendingOrder.event_id,
        customer_name: "",
        observation: "",
        customer_paid_value: "0",
        order_amount: "0",
        products: [],
      })
      form.clearErrors()
      setButtonDisabled(true)
      setCashSessionVersion((v) => v + 1)
      resetCheckout()
    } catch (error) {
      showNotification({
        title: "Falha ao registrar pedido",
        message: error instanceof Error ? error.message : "Não foi possível registrar o pedido",
        color: "red",
      })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Box>
      <OrderCheckoutModal
        opened={pendingOrder !== null}
        submitting={submitting}
        change={checkoutChange(pendingOrder)}
        takeAway={takeAway}
        leaveChangeAsCredit={leaveChangeAsCredit}
        observation={observation}
        onTakeAwayChange={setTakeAway}
        onLeaveChangeAsCreditChange={setLeaveChangeAsCredit}
        onObservationChange={setObservation}
        onCancel={() => { if (!submitting) resetCheckout() }}
        onConfirm={() => void handleConfirmOrder()}
      />
      <FormProvider form={form}>
        <form onSubmit={form.onSubmit(handleOnSubmit)} onReset={form.onReset}>
          <OrderItemInputs cashSessionVersion={cashSessionVersion} />
          <ProductsTable />
          <SummaryCardList key={cashSessionVersion} setButtonDisabled={setButtonDisabled} />
          <Button type="submit" size="lg" mt="md" fullWidth disabled={buttonDisabled}>
            Registrar Pedido
          </Button>
        </form>
      </FormProvider>
    </Box>
  )
}

function checkoutChange(order: OrderFormValues | null): number {
  if (!order) return 0
  return checkoutChangeAmount(order.customer_paid_value, order.order_amount)
}

export default OrderForm