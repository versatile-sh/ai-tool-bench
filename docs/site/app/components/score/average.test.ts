import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import type { Proof } from '../../../src/data/proofs.ts'
import type { Filled } from '../../../src/data/scorecard.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { Average } from './average.tsx'

const proof = (id: string): Proof => ({ id, job: id, value: [100, 60], change: -40 })

const read = (own: number, proven: boolean): Filled => ({
  id: 'read',
  sides: [{ value: 100 }, { value: own }],
  mark: own > 100 ? 'worse' : 'better',
  proven,
})

/** The row over all examples as a program reads it. */
function rowOf(page: string, row: Filled): string {
  const part = createElement(Average, {
    rows: [row],
    proofs: [proof('one'), proof('two')],
    kind: 'outputs',
    lost: false,
  })
  const Page = createRoutesStub([{ path: '*', Component: () => part }])
  const html = renderToStaticMarkup(createElement(Page, { initialEntries: [page] }))
  return toMarkdown(`<main>${html}</main>`, () => [])
}

describe('the row over all examples of a text test', () => {
  test('says in a word what its colour says', () => {
    expect(rowOf('/ai', read(60, true))).toContain('-40.0% better')
    expect(rowOf('/ai', read(150, true))).toContain('+50.0% worse')
    expect(rowOf('/pt-br/ai', read(60, true))).toContain('-40,0% melhor')
  })

  test('has no such word, but a note, while the difference may be chance', () => {
    const row = rowOf('/ai', read(60, false))
    expect(row).toContain('No colour: may be chance')
    expect(row).not.toContain('better')
  })
})
