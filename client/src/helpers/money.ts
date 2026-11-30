export function moneyAmount(value: unknown): number {
  const amount = Number(String(value ?? 0))
  return Number.isFinite(amount) ? amount : 0
}
