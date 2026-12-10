export function appModalStyles() {
  return {
    content: {
      backgroundColor: "var(--generic-blue)",
      borderRadius: 12,
    },
    header: {
      backgroundColor: "var(--generic-blue)",
      marginBottom: 0,
      paddingBottom: "var(--mantine-spacing-xs)",
    },
    title: {
      color: "var(--main-color)",
      fontWeight: 700,
      fontSize: "1.1rem",
    },
    close: {
      color: "var(--main-color)",
      "&:hover": {
        backgroundColor: "rgba(255, 255, 255, 0.08)",
      },
    },
    body: {
      paddingTop: "var(--mantine-spacing-md)",
    },
  }
}