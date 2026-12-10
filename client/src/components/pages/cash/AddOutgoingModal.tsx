import { Box, Button, Stack } from "@mantine/core"
import {
  AppModal,
  AppSelect,
  CurrencyNumberInput,
  ModalFooterActions,
  appModalFieldStyles,
  useForm,
  useDisclosure,
  showNotification,
} from "../../../ui"
import { RealIcon } from "./RealIcon"
import { createOutgoing, getOutgoings } from "../../../hooks/useAPI";
import { OutgoingOptionType, OutgoingType } from "../../../models/Outgoing";
import { useEffect, useState } from "react";
import { buildOutgoingDescriptionList } from "../../../helpers/SelectLists";
import { useSession } from "../../../hooks/useSession";

function AddOutgoingModal() {
  const [outgoingDescriptions, setOutgoingDescriptions] = useState<OutgoingOptionType[]>([]);
  const { openEvent, openEventHydrated } = useSession()

  useEffect(() => {
    getOutgoings().then((response: OutgoingType[]) => {
      const list = buildOutgoingDescriptionList(response)
      setOutgoingDescriptions(list)
    })
  }, [])

  const [opened, { open, close: closeModal }] = useDisclosure(false)

  const form = useForm({
    initialValues: {
      outgoing_description: "",
      outgoing_amount: undefined,
      event_id: openEvent.event_id
    }
  })

  useEffect(() => {
    if (openEventHydrated && openEvent.event_id > 0) {
      form.setFieldValue("event_id", openEvent.event_id)
    }
  }, [openEventHydrated, openEvent.event_id]) // eslint-disable-line react-hooks/exhaustive-deps

  const handleOnSubmit = async (outgoing: OutgoingType): Promise<void> => {
    try {
      await createOutgoing(outgoing)
      closeModal()
      form.reset()
    } catch (error) {
      const message = error instanceof Error ? error.message : "Não foi possível registrar a despesa"
      showNotification({
        title: "Falha ao registrar despesa",
        message,
        color: "red",
      })
    }
  }

  return (
    <Box>
      <AppModal
        onClose={closeModal}
        opened={opened}
        title="Registar despesa"
      >
        <form onSubmit={form.onSubmit(handleOnSubmit)} onReset={form.onReset}>
          <Stack spacing="md">
            <AppSelect
              size="md"
              styles={appModalFieldStyles}
              onCreate={(query) => {
                const item: OutgoingOptionType = { value: query, label: query };
                setOutgoingDescriptions((current: OutgoingOptionType[]) => [...current, item]);
                return item;
              }}
              getCreateLabel={(query) => `+ Adicionar ${query}`}
              data={outgoingDescriptions}
              creatable
              searchable
              label="Selecione o fornecedor"
              placeholder="Digite o nome do fornecedor"
              required
              {...form.getInputProps("outgoing_description")}
            />
            <CurrencyNumberInput
              size="md"
              icon={<RealIcon />}
              label="Valor"
              required
              placeholder="0"
              styles={appModalFieldStyles}
              {...form.getInputProps("outgoing_amount")}
            />
          </Stack>
          <ModalFooterActions
            onCancel={closeModal}
            confirmLabel="Salvar"
            cancelLabel="Voltar"
          />
        </form>
      </AppModal>

      <Button size="md" my="md" bg="red" color="red" onClick={open} fullWidth>
        Registrar despesa
      </Button>
    </Box>
  )
}

export default AddOutgoingModal