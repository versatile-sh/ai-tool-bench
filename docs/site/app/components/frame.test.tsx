import { describe, expect, test } from 'bun:test'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { PROGRAM, PROGRAM_PAGE } from '../../src/data/program.ts'
import { LinkProvider } from '../kit/link.tsx'
import { Header, type Entry, type Outside } from './frame.tsx'
import { SiteLink } from './site-link.tsx'
import { USE_VXC, VXC_SITE } from './vxc/words.ts'

const LINKS: Entry[] = [
  { to: '/ai', label: 'AI tools' },
  { to: PROGRAM_PAGE, label: PROGRAM, own: true },
  { to: '/how', label: 'How we test' },
]

const header = (page: string, outside?: Outside): string =>
  renderToStaticMarkup(
    <MemoryRouter initialEntries={[page]}>
      <LinkProvider link={SiteLink}>
        <Header links={LINKS} outside={outside} />
      </LinkProvider>
    </MemoryRouter>,
  )

/** The inside of the element that holds a text, from the start of its tag. */
const linkOf = (html: string, label: string): string => {
  const at = html.indexOf(label)
  return html.slice(html.lastIndexOf('<a', at), html.indexOf('</a>', at))
}

describe('the header', () => {
  test('keeps our own tool out of the menu and makes it the last thing, shaped like the controls beside it', () => {
    const html = header('/')
    const menu = html.slice(html.indexOf('<nav'), html.indexOf('</nav>'))
    expect(menu).toContain('AI tools')
    expect(menu).toContain('How we test')
    expect(menu).not.toContain(PROGRAM)
    expect(linkOf(html, PROGRAM)).toContain('class="k-button"')
    expect(linkOf(html, PROGRAM)).toContain('data-kind="main"')
    expect(html.lastIndexOf('<a')).toBe(html.lastIndexOf('<a', html.indexOf(PROGRAM)))
  })

  test('gives the place of our program to the tool that the page is about', () => {
    const html = header('/vxc', { href: VXC_SITE, label: USE_VXC.en })
    expect(html).not.toContain(PROGRAM)
    expect(linkOf(html, USE_VXC.en)).toContain(`href="${VXC_SITE}"`)
  })

  test('shows both languages and presses in the one of the page', () => {
    for (const [page, tag] of [
      ['/', 'en'],
      ['/pt-br', 'pt-BR'],
    ] as const) {
      const html = header(page)
      expect(html.match(/aria-current="true"/g)).toHaveLength(1)
      expect(html).toMatch(new RegExp(`hrefLang="${tag}"[^>]*aria-current="true"`, 'i'))
    }
  })

  test('marks the page that is open, and no entry on the first page', () => {
    expect(header('/')).not.toContain('aria-current="page"')
    for (const [page, label] of [
      ['/how/fair', 'How we test'],
      [PROGRAM_PAGE, PROGRAM],
      [`/pt-br${PROGRAM_PAGE}`, PROGRAM],
    ] as const) {
      const html = header(page)
      expect(html.match(/aria-current="page"/g)).toHaveLength(1)
      expect(linkOf(html, label)).toContain('aria-current="page"')
    }
  })
})
