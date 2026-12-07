import SummaryCard from "./SummaryCard"
import { useState } from "react"
import { useCashCart } from "../hooks/useCashCart"
import CustomSimpleGrid from "./CustomSimpleGrid"
import { useFormContext } from "../hooks/formContext"

function SummaryCardList({ setButtonDisabled }: { setButtonDisabled: (disabled: boolean) => void }) {
  const [changeOfMoney, setChangeOfMoney] = useState(0)
  const [paidAmount, setPaidAmount] = useState(0)

  const { orderAmount, setOrderAmount } = useCashCart()
  const form = useFormContext()

  const handleOnChange = (value: number): void => {
    setPaidAmount(value)
    form.setFieldValue("customer_paid_value", value)
  }

  const handleOnBlur = (): void => {
    setButtonDisabled(false)
    setChangeOfMoney(paidAmount - orderAmount)
  }

  return (
    <CustomSimpleGrid mt="md" cols={3}>
      <SummaryCard
        title="Total"
        readonly
        amount={orderAmount}
        onChange={setOrderAmount}
      />
      <SummaryCard
        description="0 se ainda não pagou"
        title="Valor pago"
        placeholder="0"
        onChange={handleOnChange}
        onBlur={handleOnBlur}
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