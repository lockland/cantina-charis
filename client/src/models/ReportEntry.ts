import DecimalFormatter from "../helpers/Decimal"
import { moneyAmount } from "../helpers/money"

export interface ReportEntryData {
  event_id: number
  event_name: string
  open_amount: unknown
  incoming: unknown
  outgoing: unknown
  debits: unknown
  credits_received: unknown
  balance: unknown
  liquid_funds: unknown
  created_at?: string | Date
}

export default class ReportEntry {
  constructor(
    public event_id: number,
    public event_name: string,
    public open_amount: number,
    public incoming: number,
    public outgoing: number,
    public debits: number,
    public credits_received: number,
    public balance: number,
    public liquid_funds: number,
    public created_at?: Date,
  ) {}

  static buildFromData(data: ReportEntryData): ReportEntry {
    return new ReportEntry(
      data.event_id,
      data.event_name,
      moneyAmount(data.open_amount),
      moneyAmount(data.incoming),
      moneyAmount(data.outgoing),
      moneyAmount(data.debits),
      moneyAmount(data.credits_received),
      moneyAmount(data.balance),
      moneyAmount(data.liquid_funds),
      new Date(data.created_at || ""),
    )
  }

  getFormattedOpenAmount(): string {
    return DecimalFormatter.format(this.open_amount)
  }

  getFormattedIncoming(): string {
    return DecimalFormatter.format(this.incoming)
  }

  getFormattedOutgoing(): string {
    return DecimalFormatter.format(this.outgoing)
  }

  getFormattedDebits(): string {
    return DecimalFormatter.format(this.debits)
  }

  getFormattedCreditsReceived(): string {
    return DecimalFormatter.format(this.credits_received)
  }

  getFormattedBalance(): string {
    return DecimalFormatter.format(this.balance)
  }

  getFormattedLiquidFunds(): string {
    return DecimalFormatter.format(this.liquid_funds)
  }

  getFormattedCreatedAt(): string | undefined {
    return this.created_at?.toLocaleDateString("pt-BR")
  }
}
