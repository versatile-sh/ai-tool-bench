import { PROGRAM_PAGE } from './data/program.ts'
import { INSTALL_HOST, installScript, SOURCE } from './data/select.ts'
import { EDGE_CACHE, securityHeaders } from './headers.ts'
import { localize } from './languages.ts'
import { PUBLIC } from './machine/address.ts'

const wantsPage = (headers: Headers): boolean => headers.get('accept')?.includes('text/html') ?? false

const wantsPortuguese = (headers: Headers): boolean => /^pt\b/i.test(headers.get('accept-language') ?? '')

/** The answer of the address of our own program: a browser is led to its page, and everything else to its installer. Nothing for every other address. */
export function atInstallHost({ headers }: Pick<Request, 'headers'>, host: string): Response | undefined {
  if (host !== INSTALL_HOST) return undefined
  const page = `${PUBLIC}${localize(wantsPortuguese(headers) ? 'pt-br' : 'en', PROGRAM_PAGE)}`
  return new Response(null, {
    status: 302,
    headers: {
      ...securityHeaders,
      location: wantsPage(headers) ? page : installScript(SOURCE.repository),
      'cache-control': 'no-store',
      [EDGE_CACHE]: 'no-store',
      vary: 'accept, accept-language',
    },
  })
}
