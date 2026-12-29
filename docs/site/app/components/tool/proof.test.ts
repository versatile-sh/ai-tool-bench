import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { evalList } from '../../../src/data/evals.server.ts'
import { itemText } from '../../../src/data/item.server.ts'
import { invented } from '../../../src/machine/invented.ts'
import { trial } from '../../../src/machine/trial.ts'
import { suiteData } from '../../../src/data/store.server.ts'
import { llmsFull } from '../../../src/machine/llms.server.ts'
import { NO_PUBLIC_VERSION, testFile } from '../../../src/machine/test.server.ts'
import { suiteById } from '../../../src/suites.ts'
import { toolHead, toolProof } from './data.server.ts'
import { ProofPanel } from './proof.tsx'

/** Every published text is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const drawn = (suite: string, tool: string, id: string): string => {
  const [head, proof] = [toolHead(suite, tool), toolProof(suite, tool, id)]
  if (!head || !proof) return ''
  const page = createElement(ProofPanel, { head, proof })
  return renderToStaticMarkup(createElement(MemoryRouter, { initialEntries: ['/'] }, page))
}

const raws = (html: string): string[] =>
  [...html.matchAll(/ href="([^"]+\/raw\/[^"]+)"/g)].map(([, address = '']) => address)

test('the limits of every test stand in the language of the page, also with the counts that a recording adds', () => {
  const english = evalList().flatMap(({ suite, tool, id }) => {
    const limits = toolProof(suite, tool, id)?.limits
    return limits && limits.en === limits['pt-br'] ? [`${tool} ${id}`] : []
  })
  expect(english).toEqual([])
})

test('every test shows its texts or says where the work of its sessions stands', () => {
  const silent = evalList().filter(({ suite, tool, id }) => {
    const proof = toolProof(suite, tool, id)
    return (proof?.work === undefined) !== (proof?.texts ?? []).length > 0
  })
  expect(silent.map(({ id }) => id)).toEqual([])
})

describe('the texts on the page with the proof of a test', () => {
  test.each(evalList())('$tool $id: every link opens a text', ({ suite, tool, id }) => {
    const html = drawn(suite, tool, id)
    const dead = raws(html).filter((address) => {
      const [, , , test_, item, , side] = address.split('/')
      return itemText(suite, tool, test_, item, side) === undefined
    })
    expect(html).not.toBe('')
    expect(dead).toEqual([])
  })

  describe('when one of them is not published', () => {
    const { begin, end } = trial(
      invented({
        id: 'rtk-commands',
        names: ['log'],
        wanted: [2],
        sides: [
          { name: 'raw', role: 'baseline', values: [40], texts: [undefined] },
          { name: 'rtk', role: 'candidate', values: [20], texts: ['two\n'] },
        ],
      }),
    )
    beforeAll(begin)
    afterAll(end)

    test('it has its length, no link and a word about it', () => {
      const html = drawn('ai', 'rtk', 'rtk-commands')
      expect(raws(html)).toEqual(['/ai/rtk/rtk-commands/log/raw/rtk'])
      expect(html).toContain('>Without: 812</span>')
      expect(html).toContain('A number without a link stands for a text that is not published')
    })
  })
})

const change = (job: string, side: string): Record<string, string> => ({
  [`cases/rtk-commands/proof/${job}/${side}/1.1/changes.diff`]: 'a change',
})

describe('the work of whole jobs on the page with the proof of a test', () => {
  const { begin, end } = trial({
    ...invented({
      id: 'rtk-commands',
      names: ['log', 'show', 'status'],
      wanted: [2, 2, 2],
      sides: [
        { name: 'raw', role: 'baseline', values: [40, 40, 40] },
        { name: 'rtk', role: 'candidate', values: [20, 20, 20] },
      ],
    }),
    'cases/rtk-commands/recording.json': '{}',
    ...change('log', 'raw'),
    ...change('log', 'rtk'),
    ...change('show', 'rtk'),
  })
  beforeAll(begin)
  afterAll(end)

  test('leads to the record and, for each job, to what both sides changed', () => {
    const html = drawn('ai', 'rtk', 'rtk-commands')
    const folders = [...html.matchAll(/href="[^"]*\/proof\/([^"]+)"/g)].map(([, folder]) => folder)
    expect(folders).toEqual(['log/raw', 'log/rtk', 'show/rtk'])
    expect(html).toContain('>The record of all sessions</a>')
    expect(html).toContain('Without: –')
    expect(html).not.toContain('only the numbers')
  })
})

test('a tool that stood beside a program of ours keeps its own version', () => {
  const beside = toolHead('ai', 'logzip')?.tests.find(({ id }) => id === 'work-pasted-log')
  expect(beside).toMatchObject({ version: '2.2.0', unreleased: undefined })
})

const waiting = evalList().flatMap(({ suite, tool, id }) => {
  const entry = suiteData(suiteById(suite)!).cases.find((one) => one.id === id && one.tool === tool)
  return entry?.publicWith ? [{ suite, tool, id, release: entry.publicWith }] : []
})

test('the long text for programs says that a program is not released yet only while one is not', () => {
  const lines = llmsFull('en')
    .split('\n')
    .filter((line) => line.includes(NO_PUBLIC_VERSION.not_measured.en))
  expect(lines.length > 0).toBe(waiting.length > 0)
  expect(lines.filter((line) => line.includes('newest'))).toEqual([])
})

describe('a test of a program that nobody can get yet', () => {
  test.each(waiting)('$tool $id says so, gives no address and no version', ({ suite, tool, id, release }) => {
    const html = drawn(suite, tool, id)
    const { inputs } = toolProof(suite, tool, id)!
    const missing = inputs.filter(({ unreleased }) => unreleased)
    expect(html).not.toContain(`/releases/download/v${release}/`)
    if (missing.length > 0) expect(html).toContain('A program of this test is not released yet')
    expect(html.split('<small>not released yet</small>')).toHaveLength(missing.length + 1)
    expect(toolHead(suite, tool)?.tests.find((one) => one.id === id)).toMatchObject({ unreleased: true })
    expect(toolHead(suite, tool)?.tests.find((one) => one.id === id)?.version).toBeUndefined()
    const file = testFile(tool, id)!
    expect(JSON.stringify(file.inputs)).not.toContain(`/releases/download/v${release}/`)
    expect(file.version.tested).toEqual(NO_PUBLIC_VERSION)
  })
})
