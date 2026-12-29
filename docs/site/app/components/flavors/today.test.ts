import { expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { LENGTHS, PAGE_LINKS } from '../../../src/data/flavor-lengths.ts'
import { KIND_RESULT, kindsAsked, switchOnOf } from '../../../src/data/short-outputs.server.ts'
import { dataRoot } from '../../../src/root.ts'
import { digestOf } from '../summary/data.server.ts'
import { BothCounts } from './both-counts.tsx'
import { flavorRows, JSON_TEST, LOG_TEST } from './rows.ts'
import { FlavorsToday } from './today.tsx'

const read = (file: string): string => readFileSync(join(dataRoot(), file), 'utf8')

const digest = digestOf('ai', 'flavors')
const switchOn = switchOnOf('flavors')
if (!digest || !switchOn) throw new Error('flavors has no results')
const kinds = kindsAsked()
const rows = flavorRows(digest, switchOn, kinds)

const textOf = (at: string): string =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [at] },
      createElement(FlavorsToday, { rows, asked: [...switchOn.tests, kinds.test], refusal: kinds.refusal }),
    ),
  )

const bothCounts = (at: string, id: string) =>
  renderToStaticMarkup(
    createElement(MemoryRouter, { initialEntries: [at] }, createElement(BothCounts, { test: id })),
  )

test('every flavor has its row, in order', () => {
  expect<string[]>(rows.map(({ id }) => id)).toEqual(Object.keys(LENGTHS).filter((id) => id !== 'web page'))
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

test('the length of a pasted log and its facts come from its result', () => {
  const [log] = JSON.parse(read('results/flavors-log.json')).comparisons
  expect(-log.metrics.tokens.total_change_pct).toBe(LENGTHS['pasted log'].shorter)
  expect([log.facts_kept, log.facts_wanted]).toEqual([
    LENGTHS['pasted log'].still.there,
    LENGTHS['pasted log'].still.of,
  ])
  const cuts = ['clock times', 'name=value pairs', 'paths', 'network addresses'].map(
    (kind) => log.facts_by_kind[`${kind} in one piece`],
  )
  const [kept, wanted] = ['facts_kept', 'facts_wanted'].map((of) =>
    cuts.reduce((sum, kind) => sum + kind[of], 0),
  )
  const { times, pairs, paths, addresses } = LENGTHS['pasted log'].cut
  expect<{ lost: number; of: number }[]>([times, pairs, paths, addresses]).toEqual(
    cuts.map((kind) => ({ lost: kind.facts_wanted - kind.facts_kept, of: kind.facts_wanted })),
  )
  const [there, all] = [log.facts_kept - kept, log.facts_wanted - wanted].map((n) => n.toLocaleString('en'))
  for (const page of ['cases/flavors-log/case.toml', 'docs/FUNCTIONS.md'])
    expect(read(page)).toContain(`${there} of ${all} facts`)
})

test('the page of the log test shows the count without the facts that came later', () => {
  const english = bothCounts('/ai/flavors', 'flavors-log')
  expect(english).toContain(
    '1,417 of 1,998 clock times, 387 of 1,013 name=value pairs, 66 of 244 paths and 14 of 129 network addresses',
  )
  expect(english).toContain('6,763 of 6,763 are there')
  expect(english).toContain('after the first result was read')
  expect(bothCounts('/pt-br/ai/flavors', 'flavors-log')).toContain('6.763 de 6.763 estão lá')
  expect(bothCounts('/ai/flavors', 'flavors-json')).toBe('')
})

test('the web page count and the day of the JSON test are the published ones', () => {
  expect(read('docs/FUNCTIONS.md')).toContain(`**${PAGE_LINKS.toLocaleString('en')} of`)
  for (const { id, day } of [JSON_TEST, LOG_TEST])
    expect(read(`results/${id}.md`)).toContain(`| **Date** | ${day} |`)
})

test('only the proven savings of whole jobs that lose nothing and need no yes are green', () => {
  const markup = textOf('/ai/flavors')
  expect(markup.match(/class="k-state" data-tone="good"/gu)).toHaveLength(1)
  expect(markup).toContain('7.6% cheaper')
  expect(markup).toContain('10.8% cheaper')
  expect(markup).toContain('by estimate, not tested')
  expect(markup).toContain('Whole jobs with the command forms are not tested.')
})

test('the web page row names the tool that wins, ours for pages with fields and what was counted', () => {
  const [, page = ''] = textOf('/ai/flavors').split('>Web page</th>')
  const [row = ''] = page.split('</tr>')
  expect(row).toContain('html-to-markdown wins, Setsuzoku calls it')
  expect(row).toContain('offers it for a pasted page with form fields')
  expect(row).toContain('in 15 of 135 sessions with Markdown, 3 with our form and 1 with HTML')
  expect(row).toContain('were not tested')
})

test('the forms of searches, commits, paths and joined lines show the answers of their kind', () => {
  const published = new Map(
    [
      ...read(`${KIND_RESULT}/README.md`).matchAll(
        /^\| (\w+) \| [^|]+ \| (\d+) of (\d+) \| (\d+) of \d+ \|/gmu,
      ),
    ].map(([, kind = '', plain, of, short]) => [
      kind,
      { short: Number(short), plain: Number(plain), of: Number(of) },
    ]),
  )
  const shared = rows.filter(({ kind }) => kind)
  expect(shared.map(({ id, kind }) => [id, kind])).toEqual([
    ['grep', 'search'],
    ['git grep', 'search'],
    ['rg', 'search'],
    ['git log', 'history'],
    ['git ls-files', 'paths'],
    ['grep -l', 'paths'],
    ['git status --short', 'joined'],
    ['wc -l', 'joined'],
    ['several commands', 'joined'],
  ])
  for (const { kind = '', right, job } of shared) {
    expect(right).toEqual(published.get(kind))
    expect(job).toEqual({ is: 'untested' })
  }
})

test('the page says which answers are missing because Claude refused a session', () => {
  expect(textOf('/ai/flavors')).toContain('projects, evilginx2,')
  expect(textOf('/ai/flavors')).toContain('that is the 99 of 102.')
  expect(textOf('/pt-br/ai/flavors')).toContain('por isso 99 de 102.')
  expect(textOf('/ai/flavors')).toContain('lines of several commands')
  expect(textOf('/ai/flavors')).toContain(`/${KIND_RESULT}/README.md`)
})

test('no version is offered as a download, and none is called the next one', () => {
  expect(textOf('/ai/flavors')).not.toMatch(/download|release/iu)
  expect(textOf('/ai/flavors')).not.toContain('next version')
})

test('the Portuguese page has its own words', () => {
  const markup = textOf('/pt-br/ai/flavors')
  expect(markup).toContain('Todos os flavors, hoje')
  expect(markup).toContain('Ainda não testado com o Claude')
  expect(markup).toContain('7,6% mais barata')
})

test('the form for logs says its version, that it is not faster, and what logzip did', () => {
  type Metric = { verdict: string; geomean_change_pct: number }
  const comparisons: { arm: string; against: string; metrics: Record<string, Metric> }[] = JSON.parse(
    read(`results/${LOG_TEST.id}.json`),
  ).comparisons
  expect(textOf('/ai/flavors')).toContain('asks you first: some times, paths and addresses cut in the middle')
  const price = (against: string) =>
    comparisons.find((one) => one.arm === 'log' && one.against === against)?.metrics['cost in dollars']
      ?.verdict
  expect([price('plain'), price('logzip')]).toEqual(['improves', 'not proven'])
  expect(textOf('/ai/flavors')).toContain('The form for pasted logs asks you first')
  const first = comparisons.find(({ arm, against }) => arm === 'log' && against === 'plain')?.metrics[
    'time to the first answer in ms'
  ]
  expect(Math.round(first?.geomean_change_pct ?? 0)).toBe(14)
  expect(textOf('/ai/flavors')).toContain('the first words came 14% later')
  expect(textOf('/pt-br/ai/flavors')).toContain(`href="/pt-br/ai/flavors/tests/${LOG_TEST.id}"`)
})
