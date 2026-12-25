import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import type { Segment } from '../../../src/data/facts.ts'
import { examplesOf } from './example.server.ts'
import {
  askedBy,
  fileOf,
  headOf,
  misfit,
  ROWS,
  rowsOf,
  shownLines,
  titlesOf,
  type Recorded,
} from './example.ts'
import { Example } from './example.tsx'

/** Every text of a tool is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const lines = (...texts: string[]): Segment[][] => texts.map((text) => [{ text }])
const textsOf = (all: ReturnType<typeof shownLines>) =>
  all.map(({ runs }) => runs.map((run) => run.text).join(''))
const numbered = (count: number) => lines(...Array.from({ length: count }, (_, index) => `line ${index}`))

const sidesOf = ({ page }: Recorded) => {
  const [stretch] = page.stretches
  if (stretch?.kind !== 'changed') throw new Error('an example compares two sides')
  return stretch
}

const drawn = (examples: Recorded[]) => {
  const Stub = createRoutesStub([
    { path: '/', Component: () => createElement(Example, { examples, name: 'rtk' }) },
  ])
  return renderToStaticMarkup(createElement(Stub))
}

const marks = (one: Recorded) => sidesOf(one).before.some(({ runs }) => runs.some(({ over }) => over))

describe('a recorded command', () => {
  test('drops the steps that only prepare its folder', () => {
    expect(askedBy('cd /inputs/x && export A=1 && git log -n 10')).toBe('git log -n 10')
  })

  test('writes a commit as git writes it, short', () => {
    expect(askedBy('git diff bc098406af9537aacc436cb2ea777fbc9ff4c5aa HEAD')).toBe('git diff bc09840 HEAD')
  })

  test('is called by its program, with the subcommand of git', () => {
    expect(headOf('git status --short')).toBe('git status')
    expect(headOf('ls -R django/db')).toBe('ls')
  })

  test('that always ran the same program is told apart by what it ran on', () => {
    expect(fileOf('cat src/flask/ctx.py')).toBe('ctx.py')
    expect(fileOf('git log --oneline -n 40  # arcadedb')).toBe('40')
    expect(fileOf('django/contrib/admin/migrations')).toBe('migrations')
  })
})

describe('the lines of one side', () => {
  test('marks what the other side lost, and nothing on a side that is not asked about', () => {
    const all: Segment[][] = [[{ text: 'keep ' }, { text: 'gone', lost: ['tool'] }]]
    expect(shownLines(all, 0, 'tool')[0]!.runs).toEqual([{ text: 'keep ' }, { text: 'gone', over: true }])
    expect(shownLines(all, 0)[0]!.runs.some(({ over }) => over)).toBe(false)
  })

  test('says where it cuts, above and below', () => {
    const shown = textsOf(shownLines(numbered(40), 5))
    expect(shown[0]).toBe('…')
    expect(shown.at(-1)).toBe('…')
    expect(shown).toHaveLength(ROWS + 2)
  })

  test('keeps whole a text that is barely longer than its side', () => {
    expect(textsOf(shownLines(numbered(ROWS + 3), 0))).not.toContain('…')
  })

  test('cuts a long line with a sign and stays about as tall as the side', () => {
    const shown = shownLines(lines('x'.repeat(5_000), 'y'.repeat(5_000)), 0)
    expect(textsOf(shown)[0]!.endsWith('…')).toBe(true)
    expect(rowsOf(shown.slice(0, -1))).toBeLessThanOrEqual(ROWS + 1)
  })

  test('starts both sides of a web page at its title', () => {
    expect(titlesOf(lines('<html>', '<head>', '<h1 id="a">T</h1>'), lines('logo', '# T'))).toEqual([2, 1])
    expect(titlesOf(lines('a', 'b'), lines('# T'))).toEqual([0, 0])
  })

  test('prefers a text that reads at a glance', () => {
    expect(misfit(900)).toBe(0)
    expect(misfit(50)).toBeGreaterThan(0)
    expect(misfit(9_000)).toBeGreaterThan(misfit(3_000))
  })
})

describe('the examples of a tool', () => {
  test('of commands hold the best known ones, one that wins and one that loses', () => {
    const found = examplesOf('ai', 'rtk')
    expect(found.length).toBeGreaterThanOrEqual(2)
    expect(found[0]!.label).toBe('git status')
    expect(found[0]!.facts?.lost).toBe(false)
    expect(found.at(-1)!.facts?.lost).toBe(true)
    expect(marks(found.at(-1)!)).toBe(true)
    expect(new Set(found.map(({ label }) => label)).size).toBe(found.length)
  })

  test('mark in every example that lost something where it was', () => {
    for (const tool of ['esbuild', 'ast-grep', 'yek', 'difftastic', 'html-to-markdown'])
      for (const one of examplesOf('ai', tool)) if (one.facts?.lost) expect(marks(one)).toBe(true)
  })

  test('say of yek that only the headers of files differ, not lines of code', () => {
    const lossy = examplesOf('ai', 'yek').find(({ facts }) => facts?.lost)!
    const page = drawn([lossy])
    expect(page).toContain('only 3 file headers differ')
    expect(page).not.toContain('lines lost')
  })

  test('show one that got longer in red', () => {
    const longer = examplesOf('ai', 'difftastic').find(({ change }) => change > 0)
    expect(longer?.tone).toBe('bad')
  })

  test('are left out where no text was recorded', () => {
    for (const tool of ['caveman', 'ponytail', 'comby', 'codemod', 'graphify'])
      expect(examplesOf('ai', tool)).toEqual([])
  })
})

describe('the block of the example', () => {
  test('names both sides, says both badges and offers the others', () => {
    const page = drawn(examplesOf('ai', 'rtk'))
    expect(page).toContain('Without')
    expect(page).toContain('With rtk')
    expect(page).toContain('shorter')
    expect(page).toContain('kept')
    expect(page).toContain('type="radio"')
    expect(page).toContain('Both whole outputs')
  })

  test('is not there without an example', () => {
    expect(drawn([])).not.toContain('y-example')
  })
})
