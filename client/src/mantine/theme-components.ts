import type { ButtonStylesParams, MantineThemeOverride } from "@mantine/core"

const labelMain = { color: "var(--main-color)" }
const bgGenericBlue = { backgroundColor: "var(--generic-blue)" }

/** Campos de formulário: usar `AppTextInput`, `AppSelect`, etc. em `mantine/ui`. */
export const mantineThemeComponents: NonNullable<MantineThemeOverride["components"]> = {
  Accordion: {
    styles: {
      panel: bgGenericBlue,
      control: { ...bgGenericBlue, fontSize: "1rem" },
      item: { ...bgGenericBlue, border: "none", color: "var(--main-color)" },
      label: { ...labelMain, fontSize: "1rem", fontWeight: 600 },
      content: { fontSize: "1rem" },
    },
  },
  Modal: {
    defaultProps: {
      radius: "md",
      padding: "lg",
      overlayProps: { opacity: 0.35, blur: 0 },
    },
    styles: {
      content: { ...bgGenericBlue, borderRadius: 12 },
      header: { ...bgGenericBlue, color: "var(--main-color)", marginBottom: 0 },
      title: { color: "var(--main-color)", fontWeight: 700 },
      close: {
        color: "var(--main-color)",
        "&:hover": { backgroundColor: "rgba(255, 255, 255, 0.08)" },
      },
      body: { paddingTop: "var(--mantine-spacing-md)" },
    },
  },
  Switch: {
    styles: {
      label: { color: "var(--main-color)" },
      track: {
        backgroundColor: "rgba(255, 255, 255, 0.35)",
        border: "none",
      },
      thumb: {
        backgroundColor: "#ffffff",
        border: "none",
      },
    },
  },
  Button: {
    styles: (_theme, _params: ButtonStylesParams, { variant }) => ({
      root: variant === "filled" ? {
        backgroundColor: "var(--button-color)",
        "&:disabled": {
          backgroundColor: "var(--button-color) !important",
          color: "#fff !important",
          opacity: 0.55,
        },
      } : {},
    }),
  },
  Tabs: {
    styles: () => ({
      tab: {
        backgroundColor: "var(--secondary-background-color)",
        fontSize: "1.5rem",
      },
    }),
  },
}
