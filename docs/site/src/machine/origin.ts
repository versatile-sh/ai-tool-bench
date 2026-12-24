import { localize } from '../languages.ts'
import type { Words } from '../data/status.ts'
import { PUBLIC } from './address.ts'

/** The address that files for programs give for this site; a copy that runs elsewhere names its own. */
export const origin = (env: Record<string, string | undefined> = process.env): string =>
  (env['BENCH_ORIGIN'] || PUBLIC).replace(/\/+$/, '')

/** A path of this site as a whole address. */
export const full = (path: string): string => `${origin()}${path === '/' ? '' : path}`

/** The address of one page in every language. */
export const pagesOf = (path: string): Words => ({
  en: full(localize('en', path)),
  'pt-br': full(localize('pt-br', path)),
})
