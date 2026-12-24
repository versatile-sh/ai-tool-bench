import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import type { Suite } from '../suites.ts'

/** A file of the repository, the line that holds the thing when one is known, and its page on GitHub. */
export type ProofLink = { path: string; line?: number; url: string }

/** The commit the site was built from, so that a line number keeps pointing at the same line. */
export function revision(env: Record<string, string | undefined> = process.env): string {
  const given = env['BENCH_REVISION'] || env['KAMAL_VERSION'] || ''
  return /^[0-9a-f]{7,40}$/.test(given) ? given : 'main'
}

export const linkTo = (suite: Suite, path: string, line?: number): ProofLink => ({
  path,
  line,
  url: `${suite.repository}/blob/${revision()}/${path}${line ? `#L${line}` : ''}`,
})

export const folderTo = (suite: Suite, path: string): string =>
  `${suite.repository}/tree/${revision()}/${path}`

const BLANK = ' \n\r\t,:'

/** The line each value of a JSON text starts on, by its pointer; a member of an object starts on its key. */
export function jsonLines(text: string): Map<string, number> {
  const lines = new Map<string, number>()
  let at = 0
  let line = 1
  const space = () => {
    for (; at < text.length && BLANK.includes(text.charAt(at)); at++) if (text.charAt(at) === '\n') line++
  }
  const quoted = (): string => {
    const start = at++
    while (at < text.length && text.charAt(at) !== '"') at += text.charAt(at) === '\\' ? 2 : 1
    return String(JSON.parse(text.slice(start, ++at)))
  }
  const value = (pointer: string): void => {
    space()
    lines.set(pointer, line)
    const first = text.charAt(at)
    if (first === '{' || first === '[') {
      at++
      space()
      for (let index = 0; at < text.length && !'}]'.includes(text.charAt(at)); index++) {
        const start = line
        const key = first === '{' ? quoted().replaceAll('~', '~0').replaceAll('/', '~1') : String(index)
        value(`${pointer}/${key}`)
        if (first === '{') lines.set(`${pointer}/${key}`, start)
        space()
      }
      at++
    } else if (first === '"') quoted()
    else while (at < text.length && !' \n\r\t,}]'.includes(text.charAt(at))) at++
  }
  value('')
  return lines
}

/** A file of the data folder with the line of one value in it; the link has no line when the value is not found. */
export function proofOf(suite: Suite, path: string, find?: (text: string) => number | undefined): ProofLink {
  const file = join(dataRoot(), path)
  return linkTo(suite, path, find && existsSync(file) ? find(readFileSync(file, 'utf8')) : undefined)
}

/** The first line that holds a given piece of text, for a rule written in code or prose. */
export const lineWith =
  (needle: string) =>
  (text: string): number | undefined => {
    const at = text.indexOf(needle)
    return at < 0 ? undefined : text.slice(0, at).split('\n').length
  }
