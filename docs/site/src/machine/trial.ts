import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'

export const repository = join(import.meta.dir, '../../../..')

/** A data folder with only these files. No published result is in it, so a new one never changes what a test expects. */
export function trial(files: Record<string, string>): { begin: () => void; end: () => void } {
  const before = process.env['BENCH_DATA']
  let root = ''
  return {
    begin: () => {
      root = mkdtempSync(join(tmpdir(), 'bench-trial-'))
      for (const folder of ['results', 'cases', 'docs', 'skills']) mkdirSync(join(root, folder))
      for (const [path, text] of Object.entries(files)) {
        mkdirSync(dirname(join(root, path)), { recursive: true })
        writeFileSync(join(root, path), text)
      }
      process.env['BENCH_DATA'] = root
    },
    end: () => {
      if (before === undefined) delete process.env['BENCH_DATA']
      else process.env['BENCH_DATA'] = before
      rmSync(root, { recursive: true })
    },
  }
}
