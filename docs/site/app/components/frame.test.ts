import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { PROGRAM, PROGRAM_PAGE } from '../../src/data/program.ts'
import { Header, type Entry } from './frame.tsx'
import { USE_VXC, VXC_SITE } from './vxc/words.ts'

const LINKS: Entry[] = [
  { to: '/ai', label: 'AI tools' },
  { to: PROGRAM_PAGE, label: PROGRAM, own: true },
  { to: '/how', label: 'How we test' },
]

const header = (page: string): string =>
  renderToStaticMarkup(
    createElement(MemoryRouter, { initialEntries: [page] }, createElement(Header, { links: LINKS })),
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
    expect(linkOf(html, PROGRAM)).toContain('hd-control own-link')
    expect(html.lastIndexOf('<a')).toBe(html.lastIndexOf('<a', html.indexOf(PROGRAM)))
  })

  test('gives the place of our program to the tool that the page is about', () => {
    const html = renderToStaticMarkup(
      createElement(
        MemoryRouter,
        { initialEntries: ['/vxc'] },
        createElement(Header, { links: LINKS, outside: { href: VXC_SITE, label: USE_VXC.en } }),
      ),
    )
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
