import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { smallStart, type SmallStart } from './data.server.ts'
import { SmallerStart } from './start.tsx'

const passed = (count: number) => ({ passed: count, total: 142 })

const OF: SmallStart = {
  four: { change: -29, soon: -12.9, right: [passed(131), passed(134)] },
  gentle: { change: -21.5, soon: -12.6, right: [passed(131), passed(130)] },
  jobs: 41,
  projects: 16,
  href: '/tools/small-start/tests/small-start',
  gone: 'https://example.com/#what-is-gone',
}

const drawn = (of: SmallStart | undefined, at = '/') =>
  renderToStaticMarkup(
    createElement(MemoryRouter, { initialEntries: [at] }, createElement(SmallerStart, { of })),
  )

describe('the smaller start of Claude Code', () => {
  test('stands as a choice, with what one gives up and the smaller saving beside the larger one', () => {
    const page = drawn(OF)
    for (const said of [
      'Your choice',
      'never does this by itself',
      '29% cheaper job',
      'only 13% cheaper',
      '134 of 142, against 131 without it. No clear difference.',
      'Helper agents and workflows',
      'One recording so far',
      'A milder start stays off: 130 right jobs, against 131',
    ])
      expect(page).toContain(said)
  })

  test('says the same in Portuguese', () => {
    const page = drawn(OF, '/pt-br')
    for (const said of [
      'Você decide',
      'nunca faz isso sozinho',
      'Tarefa 29% mais barata',
      'Do que você abre mão',
    ])
      expect(page).toContain(said)
  })

  test('is not there before its recording proves something', () => {
    expect(drawn(undefined)).toBe('')
  })

  test('takes its numbers from the result', () => {
    const found = smallStart()
    if (!found) return
    expect(found.four.change).toBeLessThan(found.four.soon)
    expect(found.four.soon).toBeLessThan(0)
  }, 240_000)
})
