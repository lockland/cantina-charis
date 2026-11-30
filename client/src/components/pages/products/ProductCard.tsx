import { ActionIcon, Box, CloseButton, Group, Switch, Title, Tooltip } from "@mantine/core"
import { type ChangeEvent, useEffect, useState } from "react"
import EditIcon from "./EditIcon"
import EditProductModal from "./EditProductModal"
import { showNotification, useDisclosure } from "../../../ui"
import Product from "../../../models/Product"
import { toggleProductStatus, deleteProduct } from "../../../hooks/useAPI"

function ProductCard({ product, onDeleted }: { product: Product; onDeleted?: () => void }) {
  const [opened, { open, close }] = useDisclosure(false)
  const [enabled, setEnabled] = useState(product.enabled)

  useEffect(() => {
    setEnabled(product.enabled)
  }, [product.enabled])

  const handleOnChange = (event: ChangeEvent<HTMLInputElement>) => {
    const nextEnabled = event.currentTarget.checked
    setEnabled(nextEnabled)
    void toggleProductStatus(product.id).catch((error: unknown) => {
      setEnabled(product.enabled)
      showNotification({
        title: "Falha ao atualizar produto",
        message: error instanceof Error ? error.message : "Não foi possível atualizar o cardápio.",
        color: "red",
      })
    })
  }

  const handleDelete = () => {
    const value = window.prompt("Digite DELETE para excluir o produto.")
    if (value?.trim() !== "DELETE") return
    void deleteProduct(product.id)
      .then(() => onDeleted?.())
      .catch((error: unknown) => {
        showNotification({
          title: "Falha ao excluir produto",
          message: error instanceof Error ? error.message : "Não foi possível excluir o produto.",
          color: "red",
        })
      })
  }

  return (
    <Box bg="var(--secondary-background-color)" p="sm" style={{ position: "relative" }}>
      <Tooltip label="Excluir produto">
        <CloseButton
          style={{ position: "absolute", top: 8, right: 8 }}
          size="sm"
          onClick={handleDelete}
          aria-label="Excluir produto"
        />
      </Tooltip>
      <EditProductModal product={product} opened={opened} closeModal={close} onSaved={() => onDeleted?.()} />

      <Box bg="var(--generic-blue)" p="sm" mih={100}>
        <Title order={2}>{product.name}</Title>
        <Title order={3}>{product.getFormattedPrice()}</Title>
      </Box>
      <Group mt="md" w="100%" style={{ display: "flex", justifyContent: "space-between" }}>
        <Switch
          size="xl"
          checked={enabled}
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