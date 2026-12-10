import { Stack, Switch } from "@mantine/core"
import type { FormEvent } from "react"
import { AppModal, AppTextarea, ModalFooterActions, appModalFieldStyles } from "../../../ui"

interface OrderCheckoutModalProps {
  opened: boolean
  submitting: boolean
  change: number
  takeAway: boolean
  leaveChangeAsCredit: boolean
  observation: string
  onTakeAwayChange: (value: boolean) => void
  onLeaveChangeAsCreditChange: (value: boolean) => void
  onObservationChange: (value: string) => void
  onCancel: () => void
  onConfirm: () => void
}

export function OrderCheckoutModal({
  opened,
  submitting,
  change,
  takeAway,
  leaveChangeAsCredit,
  observation,
  onTakeAwayChange,
  onLeaveChangeAsCreditChange,
  onObservationChange,
  onCancel,
  onConfirm,
}: OrderCheckoutModalProps) {
  const hasChange = change > 0

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    onConfirm()
  }

  return (
    <AppModal
      opened={opened}
      onClose={onCancel}
      title="Confirmar pedido"
      closeOnClickOutside={!submitting}
      closeOnEscape={!submitting}
      withCloseButton={!submitting}
    >
      <form onSubmit={handleSubmit}>
        <Stack spacing="md">
          <Switch
            size="md"
            label="Levar"
            checked={takeAway}
            onChange={(event) => onTakeAwayChange(event.currentTarget.checked)}
            disabled={submitting}
          />
          {hasChange ? (
            <Switch
              size="md"
              label="Troco vira crédito"
              checked={leaveChangeAsCredit}
              onChange={(event) => onLeaveChangeAsCreditChange(event.currentTarget.checked)}
              disabled={submitting}
            />
          ) : null}
          <AppTextarea
            size="sm"
            label="Observação"
            placeholder="Opcional"
            value={observation}
            onChange={(event) => onObservationChange(event.currentTarget.value)}
            minRows={2}
            autosize
            disabled={submitting}
            styles={appModalFieldStyles}
          />
        </Stack>
        <ModalFooterActions
          onCancel={onCancel}
          confirmLabel="Registrar"
          confirmLoading={submitting}
          cancelDisabled={submitting}
          confirmDisabled={submitting}
        />
      </form>
    </AppModal>
  )
}