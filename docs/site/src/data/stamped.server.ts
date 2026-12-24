import { existsSync, readFileSync, statSync } from 'node:fs'

export const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null

/** A JSON file of the data, read once and again only after it changed; undefined while it is not there. */
export function stampedJson<T>(shape: (file: unknown) => T): (path: string) => T | undefined {
  const known = new Map<string, { stamp: number; value: T }>()
  return (path) => {
    if (!existsSync(path)) return undefined
    const stamp = statSync(path).mtimeMs
    const last = known.get(path)
    if (last?.stamp === stamp) return last.value
    let file: unknown
    try {
      file = JSON.parse(readFileSync(path, 'utf8'))
    } catch (error) {
      console.warn(`bench: ${path} could not be read: ${String(error)}`)
    }
    const value = shape(file)
    known.set(path, { stamp, value })
    return value
  }
}
