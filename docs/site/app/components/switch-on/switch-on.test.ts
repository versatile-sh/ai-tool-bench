import { expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createElement, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { isFlavor, LENGTHS } from '../../../src/data/flavor-lengths.ts'
import { CALLS } from '../../../src/data/select-calls.server.ts'
import { KIND_RESULT, SHORT_RESULTS, switchOnOf } from '../../../src/data/short-outputs.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { lengthWords } from '../flavors/words.ts'
import { entries } from '../results/list.server.ts'
import { SwitchOnCard } from './switch-on.tsx'

/** The rows of the table that a result page publishes: command, plain, short, of. */
const publishedIn = (result: string): string[][] =>
  [
    ...readFileSync(join(dataRoot(), result, 'README.md'), 'utf8').matchAll(
      /^\| `([^`]+)` \| (\d+) of (\d+) \| (\d+) of \d+ \|.*\| Claude reads it as well \|$/gmu,
    ),
  ].map(([, command = '', plain = '', of = '', short = '']) => [command, plain, short, of])

const [again = [], first = []] = SHORT_RESULTS.map(publishedIn)

/** The four commands of the newer test, and from the older one only what was not asked again. */
const published = [...again, ...first.filter(([command]) => command === 'git blame')]

const textOf = (element: ReactElement, at: string): string =>
  renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: [at] }, element))

const cells = (markup: string): string[] =>
  [...markup.matchAll(/<li[^>]*>(.*?)<\/li>/gu)].map(([, cell = '']) => cell.replace(/<[^>]+>/gu, ''))

const found = switchOnOf('flavors')

const SIDES = [
  ['/ai/files', 'short', 'plain', 'of'],
  ['/pt-br/ai/files', 'curta', 'comum', 'de'],
] as const

test('the card shows every published command with its published numbers', () => {
  expect(published.map(([command, , , of]) => [command, of])).toEqual([
    ['find', '102'],
    ['ls', '102'],
    ['git diff', '102'],
    ['git show', '102'],
    ['git blame', '60'],
  ])
  if (!found) throw new Error('nothing to switch on')
  for (const [at, short, plain, of] of SIDES) {
    const wanted = published.map(([command = '', right, got, all]) => {
      if (!isFlavor(command)) throw new Error(`no length for ${command}`)
      const length = lengthWords(at === '/ai/files' ? 'en' : 'pt-br', LENGTHS[command]).short
      return `${command} ${length} ${short} ${got} ${of} ${all} ${plain} ${right} ${of} ${all}`
    })
    expect(cells(textOf(createElement(SwitchOnCard, { of: found }), at))).toEqual(wanted)
  }
})

test('nothing about the commands is shown in green, and yellow marks only fewer right answers', () => {
  if (!found) throw new Error('nothing to switch on')
  const markup = textOf(createElement(SwitchOnCard, { of: found }), '/ai/files')
  expect(markup).not.toContain('data-tone="good"')
  expect(markup.match(/data-fewer/gu) ?? []).toHaveLength(
    published.filter(([, plain, short]) => Number(short) < Number(plain)).length,
  )
})

test('more right answers from a short form are never told as better work', () => {
  if (!found) throw new Error('nothing to switch on')
  const markup = textOf(createElement(SwitchOnCard, { of: found }), '/ai/files')
  expect(markup).toContain('no sign of better work')
  expect(markup).not.toContain('Yellow marks')
  expect(markup).toContain('Shorter output, whole job not tested yet')
})

test('each command links to the page of the test that its numbers come from', () => {
  expect(found?.tests.map(({ commands, projects, href }) => [commands, projects, href])).toEqual([
    [
      ['find', 'ls', 'git diff', 'git show'],
      34,
      expect.stringContaining('/sessions/short-outputs-again-result/README.md'),
    ],
    [['git blame'], 20, expect.stringContaining('/sessions/short-outputs-result/README.md')],
  ])
})

test('the program switches none of these ways on by itself', () => {
  const ways = ['lists.find', 'lists.ls', 'changes.diff', 'changes.show', 'blame.lines']
  expect(CALLS.filter(({ id }) => ways.includes(id)).map(({ standing }) => standing)).toEqual(
    ways.map(() => 'waits'),
  )
})

test('only our own flavors has them, and its proven numbers stay apart', () => {
  const listed = entries()
  expect(listed.filter(({ switchOn }) => switchOn).map(({ tool }) => tool)).toEqual(['flavors'])
  expect(listed.find(({ tool }) => tool === 'flavors')?.own).toBe(true)
  expect(switchOnOf('toon')).toBeUndefined()
})

test('the image holds the result files', () => {
  const image = readFileSync(join(import.meta.dir, '../../../Dockerfile'), 'utf8')
  const ignored = readFileSync(join(import.meta.dir, '../../../Dockerfile.dockerignore'), 'utf8')
  for (const result of [...SHORT_RESULTS, KIND_RESULT]) {
    expect(image).toContain(`COPY ${result}/result.json /app/${result}/`)
    expect(ignored).toContain(`!${result}/result.json`)
  }
})
