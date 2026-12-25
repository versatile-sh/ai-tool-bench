import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { answerLines, diffLines, endOf, END_CHARACTERS, sideLines, type Pair, type Side } from './session.ts'
import { Session } from './session.tsx'

const side = (over: Partial<Side> = {}): Side => ({
  calls: [{ tool: 'Bash', call: 'grep -rn escapeHelp .' }],
  answer: 'It is **used** by one function.',
  price_usd: 0.2,
  passed: true,
  correct: true,
  ...over,
})

const pair = (over: Partial<Pair> = {}): Pair => ({
  chosen_as: ['typical'],
  job: 'one',
  change_pct: -14.5,
  run: 1,
  request: 'who calls escapeHelp',
  without: side(),
  with: side({ price_usd: 0.15 }),
  ...over,
})

const drawn = (pairs: Pair[], tool: string) => {
  const Stub = createRoutesStub([
    { path: '/', Component: () => createElement(Session, { pairs, tool, name: tool }) },
  ])
  return renderToStaticMarkup(createElement(Stub))
}

const textsOf = (lines: ReturnType<typeof answerLines>) =>
  lines.map(({ runs }) => runs.map(({ text }) => text).join(''))

describe('an answer of a session', () => {
  test('reads as its paragraphs, headings and code, without the marks of Markdown', () => {
    const lines = answerLines('## Found\n\n**Two** callers:\n```go\na()\n```\nDone.')
    expect(textsOf(lines)).toEqual(['Found', 'Two callers:', 'a()', 'Done.'])
    expect(lines.map(({ is }) => is)).toEqual(['head', undefined, 'code', undefined])
  })

  test('keeps what stood between backticks as code', () => {
    const [first] = answerLines('Read `a.go` twice.')
    expect(first?.runs).toEqual([{ text: 'Read ' }, { text: 'a.go', code: true }, { text: ' twice.' }])
  })

  test('ends with its last whole paragraphs', () => {
    expect(endOf(`${'x'.repeat(END_CHARACTERS)}\n\nFirst.\n\nLast.`)).toBe('First.\n\nLast.')
  })

  test('ends with its last sentences where one paragraph is too long', () => {
    const end = endOf(`${'A sentence of some words. '.repeat(30)}The last one.`)
    expect(end.startsWith('\u2026 A sentence')).toBe(true)
    expect(end.endsWith('The last one.')).toBe(true)
    expect(end.length).toBeLessThanOrEqual(END_CHARACTERS + 2)
  })
})

const fileChange = (name: string) => `diff --git a/${name} b/${name}\n@@ -1 +1 @@\n+x\n`

describe('a change to the code', () => {
  test('keeps the name of each file and its changed lines, without the header of git', () => {
    const lines = diffLines(
      'diff --git a/x.go b/x.go\nindex 1..2\n--- a/x.go\n+++ b/x.go\n@@ -1 +1 @@\n-a\n+b\n',
    )
    expect(textsOf(lines)).toEqual(['x.go', '\u2026', '-a', '+b'])
  })

  test('shows the code files before the text files', () => {
    expect(textsOf(diffLines(`${fileChange('README.md')}${fileChange('b.go')}`))).toEqual([
      'b.go',
      '\u2026',
      '+x',
      'README.md',
      '\u2026',
      '+x',
    ])
  })

  test('shows the answer where a job asked a question', () => {
    expect(drawn([pair()], 'ponytail')).not.toContain('No code changed')
  })
})

describe('the sessions of a tool', () => {
  test('show the calls and the end of the answer of a tool that changes what is run', () => {
    const page = drawn([pair()], 'graphify')
    expect(page).toContain('$ grep -rn escapeHelp .')
    expect(page).toContain('End of the answer')
    expect(page).toContain('who calls escapeHelp')
  })

  test('say in badges how many calls, whether it was right and what both cost', () => {
    const page = drawn([pair({ without: side({ calls: [...side().calls, ...side().calls] }) })], 'graphify')
    expect(page).toContain('1 call against 2')
    expect(page).toContain('both right')
    expect(page).toContain('25% cheaper: $0.15 against $0.2')
  })

  test('are never green where the work with the tool was wrong', () => {
    const page = drawn([pair({ with: side({ price_usd: 0.1, correct: false, answer: 'No.' }) })], 'caveman')
    expect(page).toContain('wrong with caveman')
    expect(page).not.toContain('data-tone="good"')
  })

  test('offer the other chosen jobs by the reason they were chosen', () => {
    const page = drawn([pair(), pair({ job: 'two', chosen_as: ['largest loss'] })], 'graphify')
    expect(page).toContain('Typical')
    expect(page).toContain('Biggest loss')
    expect(page).toContain('cost 14.5% less with graphify')
  })

  test('draw nothing where none are published', () => {
    expect(drawn([], 'graphify')).toBe('')
  })

  test('keep the Portuguese words of their own labels', () => {
    expect(sideLines('calls', side(), 'pt-br').map(({ lang }) => lang)).toContain('pt-br')
  })
})
