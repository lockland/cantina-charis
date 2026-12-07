/** Estilo comum dos campos de formulário da app (antes no tema global). */
export const appFormFieldStyles = {
  label: { color: "var(--main-color)" },
  input: { border: "none" as const, borderRadius: 0 },
}

export const appDatePickerFieldStyles = {
  label: { color: "var(--main-color)" },
  input: {
    border: "none" as const,
    borderRadius: 0,
    backgroundColor: "white",
  },
}

export const appFormLabelOnlyStyles = {
  label: { color: "var(--main-color)" },
}

/** Campos dentro de modais (fundo azul): área de digitação branca e borda leve. */
export const appModalFieldStyles = {
  label: { color: "var(--main-color)" },
  input: {
    backgroundColor: "#ffffff",
    border: "1px solid #cbd5e1",
    borderRadius: 8,
    color: "#1e293b",
  },
}
