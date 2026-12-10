import { Stack, Text } from "@mantine/core"
import type { FormEvent, ReactNode } from "react"
import { AppModal, ModalFooterActions } from "../ui"

interface ConfirmActionModalProps {
  opened: boolean
  title: string
  confirmLabel?: string
  customerName?: string
  loading: boolean
  onClose: () => void
  onConfirm: () => void
  children: ReactNode
}

export function ConfirmActionModal({
  opened,
  title,
  confirmLabel = "Confirmar",
  customerName,
  loading,
  onClose,
  onConfirm,
  children,
}: ConfirmActionModalProps) {
  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!loading) {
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
          {customerName ? (
            <Text size="sm" c="var(--main-color)" fw={600}>
              {customerName}
            </Text>
          ) : null}
          {children}
        </Stack>
        <ModalFooterActions
          onCancel={onClose}
          confirmLabel={confirmLabel}
          confirmLoading={loading}
          cancelDisabled={loading}
          confirmDisabled={loading}
        />
      </form>
    </AppModal>
  )
}