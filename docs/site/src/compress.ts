import { promisify } from 'node:util'
import { brotliCompress, constants, gzip } from 'node:zlib'

export type Encoding = 'br' | 'gzip'

const brotli = promisify(brotliCompress)
const zip = promisify(gzip)
const page = 128 * 1024

/** Compresses a rendered answer at a level fit for a first request; the result is cached. */
export async function compress(raw: Uint8Array, encoding: Encoding): Promise<Uint8Array<ArrayBuffer>> {
  if (encoding === 'gzip') return new Uint8Array(await zip(raw, { level: 6 }))
  return new Uint8Array(
    await brotli(raw, { params: { [constants.BROTLI_PARAM_QUALITY]: raw.length > page ? 4 : 6 } }),
  )
}
