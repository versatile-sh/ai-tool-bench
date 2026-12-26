import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { languages, localize } from '../../../src/languages.ts'
import { choice, tableOf, way } from '../../../src/machine/invented-best.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { trial } from '../../../src/machine/trial.ts'
import { loader, meta } from '../../routes/best.tsx'
import { best } from './data.server.ts'
import { groupPath, GROUPS, groupsOf, openedBy, shownOf, type Group } from './groups.ts'
import { Jobs } from './jobs.tsx'

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const cheaper = (change_pct: number) => ({
  reason: 'named-loss',
  state: 'named_loss',
  loss: { words: 'titles', parts: [{ kind: 'titles', lost: 4, of: 48 }] },
  saving: { test: 'work-pages', change_pct, examples: 11 },
})

const TABLE = tableOf(
  [
    choice('esbuild-minify', 'read a JavaScript file', 'minify', 'esbuild', { reason: 'no-quality' }),
    choice('html-to-markdown', 'read a web page', 'html2markdown', 'html-to-markdown', cheaper(-42)),
    choice('rtk-find', 'find files', 'rtk', 'rtk', { reason: 'no-quality' }),
    choice('rtk-wc', 'count lines', 'rtk', 'rtk', { reason: 'proven', state: 'on', change_pct: -36 }),
  ],
  [
    way('rtk-wc', 'count lines', 'expert-flags', 'wc -l < file', {}),
    way('html-to-markdown', 'read a web page', 'strip-tags', 'one line of Perl', cheaper(-46)),
  ],
)

const jobs = () => {
  const found = best()
  if (!found) throw new Error('nothing is chosen')
  return found.plain.concat(found.jobs)
}

const said = (groups: Group[]) =>
  Object.fromEntries(groups.map(({ id, jobs: own }) => [id, own.map((job) => `${job.id}: ${job.kind}`)]))

const drawn = (path: string, place?: string): string =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [path] },
      createElement(Jobs, { jobs: jobs(), asked: 11, place }, 'The same under every group'),
    ),
  )

const opened = (html: string): string[] =>
  [...html.matchAll(/data-open="true" aria-labelledby="best-jobs-(\w+)"/g)].flatMap(([, id]) => id ?? [])

const answer = (group?: string): unknown => {
  try {
    return loader({ params: { group } })
  } catch (thrown) {
    return thrown
  }
}

describe('the groups of jobs', () => {
  const { begin, end } = trial({ 'results/best.json': JSON.stringify(TABLE) })
  beforeAll(begin)
  afterAll(end)

  test('begin with today: each job that has a way once, the proven one first and a tool before a plain way', () => {
    expect(said(groupsOf(jobs()))).toEqual({
      today: ['count lines: commands', 'read a web page: web'],
      plain: ['count lines: plain', 'read a web page: plain'],
      commands: ['find files: commands'],
      code: ['read a JavaScript file: code'],
    })
  })

  test('let a plain way lead only where no tool helps', () => {
    expect(said(groupsOf(jobs().filter(({ kind }) => kind === 'plain')))).toEqual({
      today: ['read a web page: plain'],
      plain: ['count lines: plain'],
    })
  })

  test('show a proven tool once, by the test in which our own program called it', () => {
    const job = jobs().find(({ id, kind }) => id === 'count lines' && kind === 'commands')
    const [first] = job?.rows ?? []
    if (!first) throw new Error('no proven row')
    const ours = Object.assign({}, first, { choice: Object.assign({}, first.choice, { ours: true }) })
    expect(shownOf({ rows: [first, ours] })).toEqual([ours])
    expect(shownOf({ rows: [first, first] }).at(0)).toBe(first)
  })

  test('stand each at an address of its own, the first one at the page itself', () => {
    const some = groupsOf(jobs().filter(({ kind }) => kind !== 'web' && kind !== 'plain'))
    expect(some.map(({ id }) => groupPath(some, id))).toEqual(['/best', '/best/commands', '/best/code'])
  })

  test('keep the page itself for today, also while nothing helps', () => {
    const rest = groupsOf(jobs().filter(({ kind }) => kind === 'code'))
    expect(said(rest)).toEqual({ today: [], code: ['read a JavaScript file: code'] })
    expect(rest.map(({ id }) => groupPath(rest, id))).toEqual(['/best', '/best/code'])
    expect(openedBy(groupsOf([]))).toBe('today')
  })

  test('open one at a time, and all of them are in the page at every address', () => {
    const groups = groupsOf(jobs())
    for (const { id: language, prefix } of languages) {
      const texts = groups.map(({ id }) => {
        const path = `${prefix}${groupPath(groups, id)}`
        const html = drawn(path, GROUPS[id].place)
        expect(opened(html)).toEqual([id])
        expect(html).toContain(`<a aria-current="page" href="${path}"`)
        return toMarkdown(`<main>${html}</main>`, () => [])
      })
      expect(new Set(texts).size).toBe(1)
      const titles = [...(texts[0] ?? '').matchAll(/^## (.+)$/gm)].map(([, title]) => title)
      expect(titles).toEqual(groups.map(({ id }) => GROUPS[id].name[language]))
      expect(texts[0]).toContain('The same under every group')
    }
  })

  test('have a page only where a group can be, and the page itself opens while that one is empty', () => {
    expect(answer()).toHaveProperty('rule')
    for (const { place } of Object.values(GROUPS)) expect(answer(place)).toHaveProperty('rule')
    for (const place of ['', 'nothing', 'plain', 'code/more'])
      expect(answer(place)).toMatchObject({ init: { status: 404 } })
    expect(openedBy(groupsOf(jobs()), GROUPS.data.place)).toBe('today')
  })

  test('name the whole page for programs that would else read it once for each group', () => {
    for (const { id } of languages) {
      const [whole, part] = ['/best', '/best/code'].map((path) => localize(id, path))
      if (!whole || !part) throw new Error('no address')
      expect(meta({ location: { pathname: part }, params: { group: 'code' } })).toContainEqual({
        tagName: 'link',
        rel: 'canonical',
        href: whole,
      })
      expect(JSON.stringify(meta({ location: { pathname: whole }, params: {} }))).not.toContain('canonical')
    }
  })
})
