import { describe, expect, test } from 'bun:test'
import { countOver, marked, pagesOf, type Wanted } from './before-after-pages.ts'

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
