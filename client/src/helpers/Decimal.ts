export default class DecimalFormatter {
  static format(value: unknown): string {
    const amount = typeof value === "number" ? value : Number.parseFloat(String(value))
    return amount.toLocaleString("pt-BR", {
      style: "currency",
      currency: "BRL",
    })
  }
}
