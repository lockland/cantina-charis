import type { MantineTheme } from "@mantine/core"

/**
 * Menu ⋮ nos cards de pedidos: transparente, com hover suave (Mantine ActionIcon variant="transparent").
 */

export const paidOrderButtonStyles = {
  root: {
    borderColor: "rgba(0, 0, 0, 0.18)",
    color: "var(--orders-card-paid-ink)",
    backgroundColor: "rgba(255, 255, 255, 0.75)",
    "&:disabled": {
      opacity: 1,
      color: "var(--orders-card-paid-ink)",
      borderColor: "rgba(0, 0, 0, 0.2)",
      backgroundColor: "rgba(255, 255, 255, 0.85)",
    },
  },
  label: { overflow: "visible" },
}

export function payOrderButtonStyles(theme: MantineTheme) {
  return {
    root: {
      backgroundColor: theme.colors.red[8],
      "&:hover": { backgroundColor: theme.colors.red[9] },
    },
    label: { overflow: "visible" },
  }
}

export function deliverOrderButtonStyles(theme: MantineTheme) {
  return {
    root: {
      backgroundColor: theme.colors.violet[8],
      "&:hover": { backgroundColor: theme.colors.violet[9] },
    },
    label: { overflow: "visible" },
  }
}

/** Largura da coluna lateral em layout flex (espelha o ActionIcon size="lg"). */
export const ORDERS_CARD_MENU_RAIL_PX = 44

export function ordersCardMenuActionIconStyles(cardIsPaid: boolean) {
  if (cardIsPaid) {
    return {
      root: {
        color: "var(--orders-card-paid-secondary)",
        "&:hover": {
          backgroundColor: "rgba(0, 0, 0, 0.06)",
        },
      },
    }
  }

  return {
    root: {
      color: "var(--orders-card-on-teal-primary)",
      "&:hover": {
        backgroundColor: "rgba(255, 255, 255, 0.14)",
      },
    },
  }
}
