import { Button, Group, Modal } from "@mantine/core"
import type { FormEvent } from "react"
import { AppTextarea, useMediaQuery } from "../../../ui"

interface OrderObservationModalProps {
  opened: boolean
  observation: string
  submitting: boolean
  onObservationChange: (observation: string) => void
  onCancel: () => void
  onConfirm: () => void
}

export function OrderObservationModal({
  opened,
  observation,
  submitting,
  onObservationChange,
  onCancel,
  onConfirm,
}: OrderObservationModalProps) {
  const isMobile = useMediaQuery("(max-width: 787px)")

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    onConfirm()
  }

  return (
    <Modal
      opened={opened}
      onClose={onCancel}
      title="Observação do pedido"
      fullScreen={isMobile}
      transitionProps={{ transition: "fade", duration: 200 }}
      closeOnClickOutside={!submitting}
      closeOnEscape={!submitting}
      withCloseButton={!submitting}
    >
      <form onSubmit={handleSubmit}>
        <AppTextarea
          size="md"
          label="Observação"
          placeholder="Digite uma observação (opcional)"
          value={observation}
          onChange={(event) => onObservationChange(event.currentTarget.value)}
          minRows={3}
          autosize
          disabled={submitting}
        />
        <Group position="right" mt="md">
          <Button type="button" variant="default" onClick={onCancel} disabled={submitting}>
            Cancelar
          </Button>
          <Button type="submit" data-autofocus loading={submitting}>
            Registrar pedido
          </Button>
        </Group>
      </form>
    </Modal>
  )
}
