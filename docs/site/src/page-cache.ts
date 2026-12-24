import { createHash } from 'node:crypto'
import { compress, type Encoding } from './compress.ts'

export type Stored = {
  status: number
  headers: Record<string, string>
  body: Uint8Array<ArrayBuffer>
  etag: string
  encoded: Map<Encoding, Promise<Uint8Array<ArrayBuffer>>>
}

const MAX_BYTES = 96 * 1024 * 1024

/** Rendered answers kept in memory, newest last, dropped from the oldest when they pass the size limit. */
export function pageCache(limit = MAX_BYTES) {
  const entries = new Map<string, Stored>()
  let bytes = 0
  return {
    get(key: string): Stored | undefined {
      const found = entries.get(key)
      if (found) {
        entries.delete(key)
        entries.set(key, found)
      }
      return found
    },
    put(key: string, status: number, headers: Record<string, string>, body: Uint8Array<ArrayBuffer>): Stored {
      const stored: Stored = {
        status,
        headers,
        body,
        etag: `"${createHash('sha1').update(body).digest('base64url')}"`,
        encoded: new Map(),
      }
      const previous = entries.get(key)
      if (previous) bytes -= previous.body.length
      entries.delete(key)
      entries.set(key, stored)
      bytes += body.length
      for (const [oldest, value] of entries) {
        if (bytes <= limit || oldest === key) break
        entries.delete(oldest)
        bytes -= value.body.length
      }
      return stored
    },
    encoded(stored: Stored, encoding: Encoding): Promise<Uint8Array<ArrayBuffer>> {
      let body = stored.encoded.get(encoding)
      if (!body) {
        body = compress(stored.body, encoding)
        stored.encoded.set(encoding, body)
      }
      return body
    },
  }
}
