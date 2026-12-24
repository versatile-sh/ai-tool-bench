import { describe, expect, test } from 'bun:test'
import { runInNewContext } from 'node:vm'
import { themeScript } from './theme.ts'

type Stored = string | null | Error

/** Runs the script of the first paint against a page that keeps `stored`, and says whether the root turned dark. */
function firstPaint(stored: Stored): boolean {
  let dark = false
  const page = {
    documentElement: { classList: { toggle: (_: string, on: boolean) => (dark = on) } },
  }
  const storage = {
    getItem: () => {
      if (stored instanceof Error) throw stored
      return stored
    },
  }
  runInNewContext(themeScript, {
    document: page,
    localStorage: storage,
    addEventListener: () => {},
    matchMedia: () => ({ matches: true, addEventListener: () => {} }),
  })
  return dark
}

describe('the theme before the first paint', () => {
  test('is light without a choice, even where the system is dark', () => {
    expect(firstPaint(null)).toBe(false)
  })

  test('is dark once the reader chose it', () => {
    expect(firstPaint('dark')).toBe(true)
  })

  test('stays light where the reader chose light or the page may keep nothing', () => {
    expect(firstPaint('light')).toBe(false)
    expect(firstPaint(new Error('denied'))).toBe(false)
  })
})
