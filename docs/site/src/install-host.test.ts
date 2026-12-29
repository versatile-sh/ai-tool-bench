import { describe, expect, test } from 'bun:test'
import { INSTALL_HOST } from './data/select.ts'
import { atInstallHost } from './install-host.ts'

const leads = (headers: Record<string, string>, host = INSTALL_HOST) =>
  atInstallHost({ headers: new Headers(headers) }, host)

describe('the address of our own program', () => {
  test('leads a terminal to the installer', () => {
    expect(leads({ accept: '*/*' })?.headers.get('location')).toBe(
      'https://raw.githubusercontent.com/versatile-sh/setsuzoku/main/install.sh',
    )
  })

  test('leads a browser to the page, in its language', () => {
    const accept = 'text/html,application/xhtml+xml,*/*;q=0.8'

    expect(leads({ accept })?.headers.get('location')).toBe('https://bench.versatile.sh/setsuzoku')
    expect(leads({ accept, 'accept-language': 'pt-BR,pt;q=0.9' })?.headers.get('location')).toBe(
      'https://bench.versatile.sh/pt-br/setsuzoku',
    )
  })

  test('is never kept, because the edge does not tell a terminal from a browser', () => {
    const answer = leads({ accept: '*/*' })

    expect(answer?.status).toBe(302)
    expect(answer?.headers.get('cache-control')).toBe('no-store')
    expect(answer?.headers.get('cloudflare-cdn-cache-control')).toBe('no-store')
  })

  test('leaves every other address alone', () => {
    expect(leads({ accept: '*/*' }, 'bench.versatile.sh')).toBeUndefined()
  })
})
