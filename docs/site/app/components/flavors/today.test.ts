import { expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { LENGTHS, PAGE_LINKS } from '../../../src/data/flavor-lengths.ts'
import { switchOnOf } from '../../../src/data/short-outputs.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { digestOf } from '../summary/data.server.ts'
import { flavorRows, JSON_TEST } from './rows.ts'
import { FlavorsToday } from './today.tsx'

const read = (file: string): string => readFileSync(join(dataRoot(), file), 'utf8')

const digest = digestOf('ai', 'flavors')
const switchOn = switchOnOf('flavors')
if (!digest || !switchOn) throw new Error('flavors has no results')
const rows = flavorRows(digest, switchOn)

const textOf = (at: string): string =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [at] },
      createElement(FlavorsToday, { rows, asked: switchOn.tests }),
    ),
  )

test('every flavor has its row, in order', () => {
  expect<string[]>(rows.map(({ id }) => id)).toEqual(Object.keys(LENGTHS))
})

test('the lengths are those of the published table', () => {
  const published = [
    ...read('docs/FUNCTIONS.md').matchAll(/^\| (`?[\w -]+`?) \| ([\d.]+)% \| (\w+), (\d+) /gmu),
  ]
  const said = published.map(([, id = '', shorter, counted, over]) =>
    [id.replaceAll('`', '').toLowerCase(), shorter, counted, over].join(' '),
  )
  expect(said).toEqual(
    Object.entries(LENGTHS).map(([id, { shorter, counted, over }]) => [id, shorter, counted, over].join(' ')),
  )
})

test('the lengths of the commands come from the characters that the test counted', () => {
  const counted = read('sessions/short-outputs-again-result/README.md')
  for (const command of ['find', 'ls', 'git diff', 'git show'] as const) {
    const [, plain, short] = new RegExp(`^\\| \`${command}\` \\| (\\d+) \\| (\\d+) \\| \\d+ \\|$`, 'mu').exec(
      counted,
    ) ?? ['', '', '']
    expect(Math.round(100 - (100 * Number(short)) / Number(plain))).toBe(LENGTHS[command].shorter)
  }
})

test('the length of JSON comes from the tokens of its result', () => {
  const result = read('results/flavors-json.md')
  const tokens = (side: string) =>
    Number(
      new RegExp(`^\\| ${side}[^|]*\\|[^|]*\\| ([\\d,]+) \\|`, 'mu').exec(result)?.[1]?.replaceAll(',', ''),
    )
  expect(Math.round(100 - (100 * tokens('flavors')) / tokens('raw'))).toBe(LENGTHS.json.shorter)
})

test('the web page count and the day of the JSON test are the published ones', () => {
  expect(read('docs/FUNCTIONS.md')).toContain(`**${PAGE_LINKS.toLocaleString('en')} of`)
  expect(read(`results/${JSON_TEST.id}.md`)).toContain(`| **Date** | ${JSON_TEST.day} |`)
})

test('only the proven saving of a whole job is green', () => {
  const markup = textOf('/ai/flavors')
  expect(markup.match(/class="k-state" data-tone="good"/gu)).toHaveLength(1)
  expect(markup).toContain('7.6% cheaper')
  expect(markup).toContain('by estimate, not tested')
  expect(markup).toContain('Whole jobs with the command forms are not tested.')
})

test('the web page says that Claude was not asked about it', () => {
  const [, page = ''] = textOf('/ai/flavors').split('>Web page</th>')
  expect(page.split('</tr>')[0]).toContain('Not tested with Claude yet')
})

test('the next version is never offered as a download', () => {
  expect(textOf('/ai/flavors')).not.toMatch(/download|release/iu)
  expect(textOf('/ai/flavors')).toContain('next version')
})

test('the Portuguese page has its own words', () => {
  const markup = textOf('/pt-br/ai/flavors')
  expect(markup).toContain('Todos os flavors, hoje')
  expect(markup).toContain('Ainda não testado com o Claude')
  expect(markup).toContain('7,6% mais barata')
})
