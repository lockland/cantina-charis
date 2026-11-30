import { Button, Group, Modal, Text } from "@mantine/core"
import { type FormEvent, useEffect, useState } from "react"
import { AppTextInput } from "../../ui"

interface ConfirmTypedDeleteModalProps {
  opened: boolean
  title: string
  description: string
  submitting: boolean
  onCancel: () => void
  onConfirm: () => void
}

export function ConfirmTypedDeleteModal({
  opened,
  title,
  description,
  submitting,
  onCancel,
  onConfirm,
}: ConfirmTypedDeleteModalProps) {
  const [phrase, setPhrase] = useState("")

  useEffect(() => {
    if (opened) {
      setPhrase("")
    }
  }, [opened])

  const confirmed = phrase.trim() === "DELETE"

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!confirmed || submitting) return
    onConfirm()
  }

  return (
    <Modal
      opened={opened}
      onClose={onCancel}
      title={title}
      closeOnClickOutside={!submitting}
      closeOnEscape={!submitting}
      withCloseButton={!submitting}
    >
      <form onSubmit={handleSubmit}>
        <Text size="sm">{description}</Text>
        <AppTextInput
          mt="md"
          label="Digite DELETE para confirmar"
          value={phrase}
          onChange={(event) => setPhrase(event.currentTarget.value)}
          disabled={submitting}
        />
        <Group position="right" mt="md">
          <Button type="button" variant="default" onClick={onCancel} disabled={submitting}>
            Cancelar
          </Button>
          <Button type="submit" color="red" loading={submitting} disabled={!confirmed}>
            Excluir
          </Button>
        </Group>
      </form>
    </Modal>
  )
}
