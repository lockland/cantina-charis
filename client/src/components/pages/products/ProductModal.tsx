import ProductListItem, { ProductDetails } from "../../../models/Product";
import { Stack } from "@mantine/core";
import {
  AppModal,
  AppTextInput,
  CurrencyNumberInput,
  ModalFooterActions,
  appModalFieldStyles,
  useForm,
} from "../../../ui";
import { RealIcon } from "../cash/RealIcon";

interface ModalProps {
  product: ProductListItem
  modalTitle: string
  opened: boolean
  submitting?: boolean
  closeModal: () => void
  onSubmit: (values: ProductDetails) => void
}

function ProductModal({ product, opened, closeModal, onSubmit, modalTitle, submitting = false }: ModalProps) {
  const form = useForm({
    initialValues: {
      product_id: product.id,
      product_name: product.name,
      product_price: (product.price) ? product.price : undefined,
    },

    validate: {
      product_name: (value) => (value.length < 3 ? "Preencha o nome do produto por favor!" : null),
      product_price: (value) => ((parseInt(value) || 0) <= 0 ? "Preencha o valor!" : null),
    }
  })

  return (
    <AppModal
      opened={opened}
      onClose={closeModal}
      title={modalTitle}
    >
      <form onSubmit={form.onSubmit(onSubmit)}>
        <Stack spacing="md">
          <AppTextInput
            label="Identificador"
            styles={appModalFieldStyles}
            {...form.getInputProps('product_id')}
            readOnly
          />
          <AppTextInput
            label="Nome do produto"
            withAsterisk
            styles={appModalFieldStyles}
            {...form.getInputProps('product_name')}
          />
          <CurrencyNumberInput
            label="Valor do produto"
            icon={<RealIcon />}
            withAsterisk
            styles={appModalFieldStyles}
            {...form.getInputProps('product_price')}
          />
        </Stack>
        <ModalFooterActions
          onCancel={closeModal}
          confirmLabel="Salvar"
          cancelLabel="Voltar"
          confirmLoading={submitting}
        />
      </form>
    </AppModal>
  )
}

export default ProductModal