import { useState } from "react"
import { updateProduct } from "../../../hooks/useAPI"
import Product, { ProductDetails } from "../../../models/Product"
import { showNotification } from "../../../ui"
import ProductModal from "./ProductModal"

interface EditModalProps {
  product: Product
  opened: boolean
  closeModal: () => void
  onSaved: () => void
}

function EditProductModal({ product, opened, closeModal, onSaved }: EditModalProps) {
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (values: ProductDetails) => {
    setSubmitting(true)
    try {
      await updateProduct(values)
      onSaved()
      closeModal()
    } catch (error) {
      showNotification({
        title: "Falha ao salvar produto",
        message: error instanceof Error ? error.message : "Não foi possível salvar o produto",
        color: "red",
      })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <ProductModal
      modalTitle="Editar produto"
      onSubmit={(values) => void handleSubmit(values)}
      product={product}
      opened={opened}
      submitting={submitting}
      closeModal={closeModal}
    />
  )
}

export default EditProductModal
