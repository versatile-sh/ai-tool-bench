import { describe, expect, test } from 'bun:test'
import { runInNewContext } from 'node:vm'
import { themeScript } from './kit/theme.ts'

type Stored = string | null | Error

/** Runs the script of the first paint against a page that keeps `stored`: whether the root turned dark, and the colour of the browser bar. */
function painted(stored: Stored): { dark: boolean; bar: string } {
  let dark = false
  let bar = ''
  const page = {
    documentElement: { classList: { toggle: (_: string, on: boolean) => (dark = on) } },
    querySelector: () => ({ setAttribute: (_: string, value: string) => (bar = value) }),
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
  return { dark, bar }
}

const firstPaint = (stored: Stored): boolean => painted(stored).dark

describe('the theme before the first paint', () => {
  test('is light without a choice, even where the system is dark', () => {
    expect(firstPaint(null)).toBe(false)
  })

  test('is dark once the reader chose it', () => {
    expect(firstPaint('dark')).toBe(true)
  })

  test('gives the bar of the browser the ground of the theme', () => {
    expect(painted(null).bar).toBe('#f8f8f9')
    expect(painted('dark').bar).toBe('#010101')
  })

  test('stays light where the reader chose light or the page may keep nothing', () => {
    expect(firstPaint('light')).toBe(false)
    expect(firstPaint(new Error('denied'))).toBe(false)
  })
})
