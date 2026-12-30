import { describe, expect, test } from 'bun:test'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { Tabs } from './tabs.tsx'

const hrefsAt = (page: string, items: Parameters<typeof Tabs>[0]['items']) => {
  const html = renderToStaticMarkup(
    <MemoryRouter initialEntries={[page]}>
      <Tabs label="Side" items={items} />
    </MemoryRouter>,
  )
  return [...html.matchAll(/href="([^"]*)"/g)].map(([, href]) => href)
}

describe('the tabs of a page', () => {
  test('stay on the page when only the question of the address changes', () => {
    const items = [
      { to: { search: '', hash: '#list' }, label: 'one', current: true },
      { to: { search: '?side=two', hash: '#list' }, label: 'two', current: false },
    ]

    expect(hrefsAt('/pt-br/ai/yek/tests', items)).toEqual([
      '/pt-br/ai/yek/tests#list',
      '/pt-br/ai/yek/tests?side=two#list',
    ])
  })

  test('lead to a page of their own when they name one', () => {
    expect(hrefsAt('/how', [{ to: '/how/evals', label: 'Evals' }])).toEqual(['/how/evals'])
  })
})
