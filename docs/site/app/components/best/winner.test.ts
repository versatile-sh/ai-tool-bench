import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { languages, localize } from '../../../src/languages.ts'
import { loader } from '../../routes/best.tsx'
import { choiceTable } from '../../../src/data/choices.server.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { beatenIn } from './data.server.ts'
import { Jobs } from './jobs.tsx'

setDefaultTimeout(300_000)

const { jobs, plain, handed, dearer, beyond, next } = loader({ params: {} })

const drawn = (path: string): string =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [path] },
      createElement(Jobs, { jobs: plain.concat(jobs), handed, beyond, next, asked: 11 }),
    ),
  )

const said = (html: string): string =>
  html
    .replaceAll(/<[^>]+>/g, ' ')
    .replaceAll(/\s+/g, ' ')
    .trim()

/** The place of the winner in each line of today. */
const winners = (html: string): string[] =>
  [...html.matchAll(/<span class="job-answer"><span>[^]*?<\/span> <b>([^]*?)<\/b>/g)].map(([, name = '']) =>
    said(name),
  )

describe.each(languages.map(({ id }) => id))('the place of the winner in %s', (language) => {
  const html = drawn(localize(language, '/best'))
  const names = winners(html)

  test('never holds a tool that is proven to cost more', () => {
    expect(dearer.length).toBeGreaterThan(0)
    expect(names.length).toBeGreaterThan(0)
    const costly = dearer.map(({ name }) => name)
    expect(names.filter((name) => costly.some((one) => name.includes(one)))).toEqual([])
  })

  test('has no red word beside it, on any line of today', () => {
    const lines = [...html.matchAll(/<span class="job-answer">[^]*?<\/summary>/g)].map(([line]) => line)
    expect(lines).toHaveLength(names.length)
    expect(
      lines.filter((line) => /data-tone="bad"|data-is="bad"|more expensive|mais car[oa]/.test(line)),
    ).toEqual([])
  })

  test('is said on every line of the other groups, or once above them where no whole job was tested', () => {
    const lines = [...html.matchAll(/<span class="job"><b>([^]*?)<\/b>/g)].map(([, line = '']) => said(line))
    expect(lines.length).toBeGreaterThan(0)
    const open = lines.filter((line) => !/(Best: nothing installed|Melhor: sem instalar nada)$/.test(line))
    const [, texts = '0'] = /class="jobs-note">\D*(\d+)/.exec(html) ?? []
    const untested = plain.filter(({ closest }) => closest && !closest.choice.wholeJobs)
    const kept = plain.filter(({ closest }) => closest?.on || closest?.named)
    expect(Number(texts)).toBe(untested.length)
    expect(open.length).toBeLessThanOrEqual(kept.length + untested.length)
    expect(lines.join(' ')).not.toMatch(/not proven|sem prova/i)
  })

  test('leaves the dearer tools behind the click of their job', () => {
    const text = toMarkdown(`<main>${html}</main>`, () => []).replaceAll('**', '')
    for (const { name } of dearer)
      expect(text).toContain(`${language === 'en' ? 'Do not use' : 'Não use'} ${name}: `)
  })
})

describe('a proven way for a pasted text', () => {
  test('stands under today, and only the one that no other beat in the same test', () => {
    const all = choiceTable()?.pasted ?? []
    const best = all.filter((one) => one.on && !beatenIn(one, all)).map(({ side }) => side)
    expect(best.length).toBeGreaterThan(0)
    expect(handed.flatMap(({ rows }) => rows.map(({ choice }) => choice.side)).toSorted()).toEqual(
      best.toSorted(),
    )
  })
})
