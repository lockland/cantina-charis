import { useNavigate } from "react-router-dom";
import ProductModal from "./ProductModal";
import { Box, Button, Group } from "@mantine/core";
import Product, { ProductDetails } from "../../../models/Product";
import { useDisclosure } from "../../../ui";
import { createProduct } from "../../../hooks/useAPI";

function AddProductModal() {
  const [opened, { open, close }] = useDisclosure(false);
  const navigate = useNavigate()

  const handleSubmit = (values: ProductDetails) => {
    createProduct(values).then(() => refreshPage())
  }

  const refreshPage = () => {
    navigate(0)
  }

  const product = new Product()

  return (
    <Box>
      <Group position="right">
        <Button onClick={open}>Adicionar produto</Button>
      </Group>

      <ProductModal
        modalTitle="Adicionar novo produto"
        onSubmit={handleSubmit}
        product={product}
        opened={opened}
        closeModal={close}
      />
    </Box>
  )
}

export default AddProductModal