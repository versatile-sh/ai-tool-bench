import { existsSync, watch } from 'node:fs'
import { join } from 'node:path'

/** A folder below the root; `deep` takes in the folders inside it. */
export type Watched = { path: string; deep?: boolean }

const complain = (error: unknown): void =>
  console.warn(`bench: no watcher for the data, it is read again from time to time: ${String(error)}`)

/** Calls `changed` when a file in one of the folders changes, and `lost` when the system stops telling. Says whether it can tell at all; never keeps the program alive. */
export function watching(
  root: string,
  folders: Watched[],
  { changed, lost }: { changed: () => void; lost: () => void },
): boolean {
  try {
    for (const { path, deep = false } of folders) {
      const folder = join(root, path)
      if (!existsSync(folder)) continue
      const watcher = watch(folder, { recursive: deep }, changed)
      watcher.unref()
      watcher.on('error', (error) => {
        complain(error)
        lost()
      })
    }
    return true
  } catch (error) {
    complain(error)
    return false
  }
}
