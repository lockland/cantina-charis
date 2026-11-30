export function observationLinesForPrint(text: string): string[] {
  const normalized = text.replace(/\r\n/g, "\n")
  const withoutTrailingBreak = normalized.endsWith("\n") ? normalized.slice(0, -1) : normalized
  if (withoutTrailingBreak.trim() === "") {
    return []
  }
  return withoutTrailingBreak.split("\n").map((line) => `* ${line}`)
}
