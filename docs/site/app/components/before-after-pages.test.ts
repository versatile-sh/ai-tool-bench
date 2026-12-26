import { describe, expect, test } from 'bun:test'
import { codeFirst, countOver, marked, pagesOf, type Wanted } from './before-after-pages.ts'

const wanted: Wanted = { words: new Set(['crucial', 'showcasing']), quotes: ['It was crucial, he said'] }

const DIFF = `diff --git a/label.md b/label.md
index 1..2 100644
--- a/label.md
+++ b/label.md
@@ -1,5 +1,5 @@
-# A Crucial Clock
+# The clock
 
-A clock showcasing its age.
+An old clock.
 Please do not touch.
`

describe('a text before and after', () => {
  test('marks each overused word, but none inside what somebody said', () => {
    expect(marked('Crucial and new', wanted)).toEqual([{ text: 'Crucial', over: true }, { text: ' and new' }])
    expect(marked('It was crucial, he said', wanted).some(({ over }) => over)).toBe(false)
  })

  test('stands the old lines beside the new ones and keeps what did not change', () => {
    const [page] = pagesOf(DIFF, wanted)
    expect(page?.file).toBe('label.md')
    expect(page && countOver(page)).toEqual([2, 0])
    expect(page?.stretches.map(({ kind }) => kind)).toContain('changed')
    expect(JSON.stringify(page?.stretches.at(-1))).toContain('Please do not touch.')
  })
})

const diffOf = (file: string, lines: number): string =>
  `diff --git a/${file} b/${file}\n--- a/${file}\n+++ b/${file}\n@@ -3,1 +3,${lines + 1} @@\n # same\n${'+  new\n'.repeat(lines)}`

describe('the files of a program', () => {
  test('begin with the code that changed the most and end with the documents', () => {
    const files: [string, number][] = [
      ['README.md', 9],
      ['a_test.go', 8],
      ['go.mod', 1],
      ['main.go', 2],
      ['store.ts', 5],
      ['test/store.ts', 7],
    ]
    const pages = codeFirst(pagesOf(files.map(([file, lines]) => diffOf(file, lines)).join(''), wanted))
    expect(pages.map(({ file }) => file)).toEqual([
      'store.ts',
      'main.go',
      'go.mod',
      'a_test.go',
      'test/store.ts',
      'README.md',
    ])
    expect(JSON.stringify(pages[0])).toContain('"is":"code"')
  })

  test('show a changed file before a new one, however long that is', () => {
    const added = `diff --git a/new.ts b/new.ts\n--- /dev/null\n+++ b/new.ts\n@@ -0,0 +1,9 @@\n${'+  new\n'.repeat(9)}`
    const pages = codeFirst(pagesOf(added + diffOf('main.ts', 1), wanted))
    expect(pages.map(({ file }) => file)).toEqual(['main.ts', 'new.ts'])
  })
})
