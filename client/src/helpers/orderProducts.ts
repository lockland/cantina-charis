import type { ProductType } from "../models/Product"

export interface OrderProductsSlice {
  orderId: number
  items: ProductType[]
  createdAt?: string
  observation?: string
}

export interface AggregatedOrderProduct {
  productId: number
  name: string
  quantity: number
}

export function aggregateOrderProducts(slices: OrderProductsSlice[]): AggregatedOrderProduct[] {
  const products = new Map<number, AggregatedOrderProduct>()

  for (const slice of slices) {
    for (const item of slice.items ?? []) {
      const quantity = Number(item.quantity) || 0
      const current = products.get(item.product_id)
      if (current) {
        current.quantity += quantity
        continue
      }
      products.set(item.product_id, {
        productId: item.product_id,
        name: item.product?.product_name?.trim() || "Produto",
        quantity,
      })
    }
  }

  return Array.from(products.values()).sort((left, right) =>
    left.name.localeCompare(right.name, "pt-BR", { sensitivity: "base" })
  )
}
