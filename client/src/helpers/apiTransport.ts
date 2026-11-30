export async function requestApi(url: string, options: RequestInit = {}): Promise<{ status: number; body: unknown }> {
  const response = await fetch(url, { ...options, credentials: "include" })
  const text = await response.text()
  if (!text) {
    return { status: response.status, body: null }
  }

  try {
    return { status: response.status, body: JSON.parse(text) as unknown }
  } catch {
    return { status: response.status, body: text }
  }
}
