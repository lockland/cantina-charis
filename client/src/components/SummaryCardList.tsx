import SummaryCard from "./SummaryCard"
import { useEffect } from "react"
import { useCashCart } from "../hooks/useCashCart"
import CustomSimpleGrid from "./CustomSimpleGrid"
import { useFormContext } from "../hooks/formContext"
import { moneyAmount } from "../helpers/money"

function SummaryCardList({ setButtonDisabled }: { setButtonDisabled: (disabled: boolean) => void }) {
  const { orderAmount } = useCashCart()
  const form = useFormContext()
  const paidValue = moneyAmount(form.values.customer_paid_value)
  const changeOfMoney = paidValue - orderAmount

  const handlePaidChange = (value: number): void => {
    form.setFieldValue("customer_paid_value", value)
  }

  useEffect(() => {
    const hasCustomer = form.values.customer_name.trim().length > 0
    const hasProducts = form.values.products.length > 0
    setButtonDisabled(!(hasCustomer && hasProducts))
  }, [form.values.customer_name, form.values.products, form.values.products.length, setButtonDisabled])

  return (
    <CustomSimpleGrid mt="md" cols={3}>
      <SummaryCard
        title="Total"
        readonly
        amount={orderAmount}
      />
      <SummaryCard
        description="0 se ainda não pagou"
        title="Valor pago"
        placeholder="0"
        amount={paidValue}
        onChange={handlePaidChange}
      />
      <SummaryCard
        title="Troco"
        readonly
        amount={changeOfMoney}
      />
    </CustomSimpleGrid>
  )
}

export default SummaryCardList