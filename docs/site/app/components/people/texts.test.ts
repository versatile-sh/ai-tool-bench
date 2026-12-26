import { describe, expect, test } from 'bun:test'
import { answersOf, notesOf } from './texts.ts'

describe('what the judge wrote down', () => {
  test('reads the words that are left and the facts that were lost', () => {
    const { left, lost, added } = notesOf(
      'LEFT label.md: crucial\nLOST height.go: never the other way round\n',
    )
    expect(left).toEqual([{ file: 'label.md', name: 'crucial' }])
    expect(lost).toEqual([{ file: 'height.go', name: 'never the other way round' }])
    expect(added).toEqual([])
  })
})

const diff = (...lines: string[]) =>
  [
    'diff --git a/checks/shop.sh b/checks/shop.sh',
    '--- /dev/null',
    '+++ b/checks/shop.sh',
    '@@ -0,0 +1 @@',
    '+exit 0',
    'diff --git a/verdicts.txt b/verdicts.txt',
    '--- /dev/null',
    '+++ b/verdicts.txt',
    `@@ -0,0 +1,${lines.length} @@`,
    ...lines.map((line) => `+${line}`),
  ].join('\n')

const said = (lines: { runs: { text: string }[] }[]) =>
  lines.map(({ runs }) => runs.map(({ text }) => text).join(''))

describe('the answers of two sides', () => {
  test('stand in the same order, and an answer that only the second side has comes last', () => {
    const { file, stretches } = answersOf(
      'verdicts.txt',
      diff('shop: broken', 'game: safe'),
      diff('clock: safe', 'game: safe', 'shop: safe'),
    )
    const [answers] = stretches
    expect(file).toBe('verdicts.txt')
    expect(answers?.kind === 'changed' && said(answers.before)).toEqual(['shop: broken', 'game: safe'])
    expect(answers?.kind === 'changed' && said(answers.after)).toEqual([
      'shop: safe',
      'game: safe',
      'clock: safe',
    ])
  })

  test('stay as they were written where one place has several lines, as in a review', () => {
    const { stretches } = answersOf(
      'verdicts.txt',
      diff('shop: a lost error', 'shop: a wrong sum'),
      diff('Two defects.', 'shop: a wrong sum'),
    )
    const [answers] = stretches
    expect(answers?.kind === 'changed' && said(answers.after)).toEqual(['Two defects.', 'shop: a wrong sum'])
  })
})
