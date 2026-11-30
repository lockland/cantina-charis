export class ApiError extends Error {
  readonly status: number
  readonly code?: string

  constructor(message: string, status: number, code?: string) {
    super(message)
    this.status = status
    this.code = code
  }
}

function recordField(body: unknown, field: string): unknown {
  if (typeof body !== "object" || body === null || !(field in body)) {
    return undefined
  }
  return (body as Record<string, unknown>)[field]
}

// One place decides what an HTTP failure does to the session.
// The transport only returns status and body.
export function readApiResult(status: number, body: unknown): unknown {
  if (status === 401) {
    window.location.reload()
    throw new ApiError("Unauthorized", status)
  }

  if (status < 200 || status >= 300) {
    const code = recordField(body, "code")
    const errorText = recordField(body, "error") ?? recordField(body, "message")
    const message = typeof errorText === "string" && errorText ? errorText : "Não foi possível concluir a operação."
    if (code === "EVENT_CLOSED") {
      window.location.href = "/"
      throw new ApiError(message, status, "EVENT_CLOSED")
    }
    throw new ApiError(message, status, typeof code === "string" ? code : undefined)
  }

  return body
}
