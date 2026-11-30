import ProductListItem, { ProductDetails } from "../../../models/Product";
import { Button, Group, Modal, Space } from "@mantine/core";
import { AppTextInput, CurrencyNumberInput, useForm, useMediaQuery } from "../../../ui";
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
  const isMobile = useMediaQuery("(max-width: 787px)");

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
    <Modal
      opened={opened}
      onClose={closeModal}
      title={modalTitle}
      fullScreen={isMobile}
      transitionProps={{ transition: 'fade', duration: 200 }}

    >
      <form
        onSubmit={form.onSubmit(onSubmit)}
      >
        <AppTextInput
          label="Identificador"
          {...form.getInputProps('product_id')}
          readOnly
        />

        <Space mt="md" />
        <AppTextInput
          label="Nome do produto"
          withAsterisk
          {...form.getInputProps('product_name')}
        />
        <Space mt="md" />

        <CurrencyNumberInput
          label="Valor do produto"
          icon={<RealIcon />}
          withAsterisk
          {...form.getInputProps('product_price')}
        />
        <Group mt="md">
          <Button fullWidth type="submit" loading={submitting}>Salvar</Button>
        </Group>
      </form>
    </Modal>
  )
}

export default ProductModal