import { Stack, Text } from "@mantine/core"
import type { FormEvent } from "react"
import {
  AppModal,
  CurrencyNumberInput,
  ModalFooterActions,
  appModalFieldStyles,
} from "../ui"
import { RealIcon } from "./pages/cash/RealIcon"

interface SettleAmountModalProps {
  opened: boolean
  title: string
  confirmLabel: string
  customerName: string
  amount: number | ""
  max?: number
  loading: boolean
  onAmountChange: (value: number | "") => void
  onClose: () => void
  onConfirm: () => void
}

export function SettleAmountModal({
  opened,
  title,
  confirmLabel,
  customerName,
  amount,
  max,
  loading,
  onAmountChange,
  onClose,
  onConfirm,
}: SettleAmountModalProps) {
  const numeric = typeof amount === "number" ? amount : Number.NaN
  const valid = Number.isFinite(numeric) && numeric > 0 && (max === undefined || numeric <= max)

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (valid && !loading) {
      onConfirm()
    }
  }

  return (
    <AppModal
      opened={opened}
      onClose={onClose}
      title={title}
      closeOnClickOutside={!loading}
      closeOnEscape={!loading}
      withCloseButton={!loading}
    >
      <form onSubmit={handleSubmit}>
        <Stack spacing="md">
          <Text size="sm" c="var(--main-color)">{customerName}</Text>
          <CurrencyNumberInput
            size="sm"
            icon={<RealIcon />}
            label="Valor"
            placeholder="0"
            value={amount}
            onChange={onAmountChange}
            min={0}
            max={max}
            disabled={loading}
            styles={appModalFieldStyles}
            data-autofocus
          />
        </Stack>
        <ModalFooterActions
          onCancel={onClose}
          confirmLabel={confirmLabel}
          confirmLoading={loading}
          cancelDisabled={loading}
          confirmDisabled={!valid || loading}
        />
      </form>
    </AppModal>
  )
}