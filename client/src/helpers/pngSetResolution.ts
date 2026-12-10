/** Térmica 58mm — área útil típica no CUPS (ex. ZJ-58 X48MMY297MM) */
export const TICKET_PRINTABLE_WIDTH_MM = 48

export const THERMAL_CAPTURE_DPI = 203

export const TICKET_CAPTURE_WIDTH_PX = Math.round((TICKET_PRINTABLE_WIDTH_MM / 25.4) * THERMAL_CAPTURE_DPI)

function crc32(chunkTypeAndData: Uint8Array): number {
  let crc = 0xffffffff
  for (let index = 0; index < chunkTypeAndData.length; index++) {
    crc ^= chunkTypeAndData[index]!
    for (let bit = 0; bit < 8; bit++) {
      const mask = -(crc & 1)
      crc = (crc >>> 1) ^ (0xedb88320 & mask)
    }
  }
  return (crc ^ 0xffffffff) >>> 0
}

function readUint32BE(bytes: Uint8Array, offset: number): number {
  return (
    (bytes[offset]! << 24) |
    (bytes[offset + 1]! << 16) |
    (bytes[offset + 2]! << 8) |
    bytes[offset + 3]!
  )
}

function writeUint32BE(bytes: Uint8Array, offset: number, value: number): void {
  bytes[offset] = (value >>> 24) & 0xff
  bytes[offset + 1] = (value >>> 16) & 0xff
  bytes[offset + 2] = (value >>> 8) & 0xff
  bytes[offset + 3] = value & 0xff
}

/** Inclui ou substitui chunk pHYs para o CUPS calcular o tamanho físico do PNG. */
export function setPngPixelsPerMeter(png: Uint8Array, pixelsPerMeter: number): Uint8Array {
  if (png.length < 33 || png[0] !== 0x89) {
    return png
  }

  let offset = 8
  let insertAt = -1
  let physRange: { start: number; end: number } | null = null

  while (offset + 12 <= png.length) {
    const length = readUint32BE(png, offset)
    const type = String.fromCharCode(png[offset + 4]!, png[offset + 5]!, png[offset + 6]!, png[offset + 7]!)
    const chunkEnd = offset + 12 + length

    if (type === "IHDR") {
      insertAt = chunkEnd
    }
    if (type === "pHYs") {
      physRange = { start: offset, end: chunkEnd }
      break
    }
    if (type === "IEND") {
      break
    }
    offset = chunkEnd
  }

  const ppm = Math.max(1, Math.round(pixelsPerMeter))
  const physData = new Uint8Array(9)
  writeUint32BE(physData, 0, ppm)
  writeUint32BE(physData, 4, ppm)
  physData[8] = 1

  const typeBytes = new TextEncoder().encode("pHYs")
  const crcInput = new Uint8Array(typeBytes.length + physData.length)
  crcInput.set(typeBytes, 0)
  crcInput.set(physData, typeBytes.length)
  const crc = crc32(crcInput)

  const chunk = new Uint8Array(4 + 4 + physData.length + 4)
  writeUint32BE(chunk, 0, physData.length)
  chunk.set(typeBytes, 4)
  chunk.set(physData, 8)
  writeUint32BE(chunk, 8 + physData.length, crc)

  if (physRange) {
    const before = png.subarray(0, physRange.start)
    const after = png.subarray(physRange.end)
    const result = new Uint8Array(before.length + chunk.length + after.length)
    result.set(before, 0)
    result.set(chunk, before.length)
    result.set(after, before.length + chunk.length)
    return result
  }

  if (insertAt < 0) {
    return png
  }

  const before = png.subarray(0, insertAt)
  const after = png.subarray(insertAt)
  const result = new Uint8Array(before.length + chunk.length + after.length)
  result.set(before, 0)
  result.set(chunk, before.length)
  result.set(after, before.length + chunk.length)
  return result
}