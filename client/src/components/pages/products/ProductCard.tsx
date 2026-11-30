import { ActionIcon, Box, CloseButton, Group, Switch, Title, Tooltip } from "@mantine/core"
import { useState } from "react"
import EditIcon from "./EditIcon"
import EditProductModal from "./EditProductModal"
import { useDisclosure } from "../../../ui"
import Product from "../../../models/Product"
import { toggleProductStatus, deleteProduct } from "../../../hooks/useAPI"
import { ConfirmTypedDeleteModal } from "../../orders/ConfirmTypedDeleteModal"

function ProductCard({ product, onDeleted }: { product: Product; onDeleted?: () => void }) {
  const [opened, { open, close }] = useDisclosure(false)
  const [deleteOpened, setDeleteOpened] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const handleOnChange = () => {
    toggleProductStatus(product.id)
  }

  const confirmDelete = async () => {
    setDeleting(true)
    try {
      await deleteProduct(product.id)
      setDeleteOpened(false)
      onDeleted?.()
    } finally {
      setDeleting(false)
    }
  }

  return (
    <Box bg="var(--secondary-background-color)" p="sm" style={{ position: "relative" }}>
      <Tooltip label="Excluir produto">
        <CloseButton
          style={{ position: "absolute", top: 8, right: 8 }}
          size="sm"
          onClick={() => setDeleteOpened(true)}
          aria-label="Excluir produto"
        />
      </Tooltip>
      <EditProductModal product={product} opened={opened} closeModal={close} onSaved={() => onDeleted?.()} />
      <ConfirmTypedDeleteModal
        opened={deleteOpened}
        title="Excluir produto"
        description="O produto será excluído. Esta ação não pode ser desfeita."
        submitting={deleting}
        onCancel={() => {
          if (!deleting) setDeleteOpened(false)
        }}
        onConfirm={() => void confirmDelete()}
      />

      <Box bg="var(--generic-blue)" p="sm" mih={100}>
        <Title order={2}>{product.name}</Title>
        <Title order={3}>{product.getFormattedPrice()}</Title>
      </Box>
      <Group mt="md" w="100%" style={{ display: "flex", justifyContent: "space-between" }}>
        <Switch
          size="xl"
          defaultChecked={product.enabled}
          onLabel="Remover do cardápio" offLabel="Adicionar ao cardápio"
          onChange={handleOnChange}
        />

        <ActionIcon
          c="var(--generic-blue)"
          title="Editar Produto"
          size="xl"
          onClick={open}
        >
          <EditIcon />
        </ActionIcon>
      </Group>
    </Box>
  )
}

export default ProductCard