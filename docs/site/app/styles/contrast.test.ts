import { describe, expect, test } from 'bun:test'
import { join } from 'node:path'

type Theme = 'light' | 'dark'
type Rgba = [number, number, number, number]

const themes: Theme[] = ['light', 'dark']
const tokens = await Bun.file(join(import.meta.dir, 'tokens.css')).text()
const tools = await Bun.file(join(import.meta.dir, 'results.css')).text()
const declared = new Map(
  [...tokens.matchAll(/(--[a-z0-9-]+):\s*([^;]+);/g)].map((match): [string, string] => [
    match[1] ?? '',
    (match[2] ?? '').replace(/\s+/g, ' ').trim(),
  ]),
)

const split = (inner: string): string[] => {
  const parts: string[] = []
  let depth = 0
  let from = 0
  for (let at = 0; at < inner.length; at++) {
    if (inner[at] === '(') depth++
    if (inner[at] === ')') depth--
    if (inner[at] === ',' && depth === 0) {
      parts.push(inner.slice(from, at))
      from = at + 1
    }
  }
  return [...parts, inner.slice(from)].map((part) => part.trim())
}

const colour = (value: string, theme: Theme): Rgba => {
  const call = /^([a-z-]+)\((.*)\)$/.exec(value)
  if (call?.[1] === 'var') return colour(declared.get(call[2] ?? '') ?? '', theme)
  if (call?.[1] === 'light-dark') return colour(split(call[2] ?? '')[theme === 'light' ? 0 : 1] ?? '', theme)
  if (call?.[1] === 'color-mix') {
    const [, first = '', second = ''] = split(call[2] ?? '')
    const [, name = '', share = '50'] = /^(.*?) (\d+)%$/.exec(first) ?? []
    const [r, g, b, a] = colour(name, theme)
    const part = Number(share) / 100
    if (second === 'transparent') return [r, g, b, a * part]
    const [x, y, z] = colour(second, theme)
    return [r * part + x * (1 - part), g * part + y * (1 - part), b * part + z * (1 - part), 1]
  }
  if (call?.[1] === 'rgb') {
    const [r = 0, g = 0, b = 0, a = 1] = (call[2] ?? '').split(/[\s/]+/).map(Number)
    return [r, g, b, a]
  }
  const hex = /^#([0-9a-f]{6})$/i.exec(value)?.[1]
  if (!hex) throw new Error(`not a colour: ${value}`)
  const [r = 0, g = 0, b = 0] = [0, 2, 4].map((at) => Number.parseInt(hex.slice(at, at + 2), 16))
  return [r, g, b, 1]
}

const over = ([r, g, b, a]: Rgba, [x, y, z]: Rgba): Rgba => [
  r * a + x * (1 - a),
  g * a + y * (1 - a),
  b * a + z * (1 - a),
  1,
]

const channel = (value: number): number => {
  const unit = value / 255
  return unit <= 0.04045 ? unit / 12.92 : ((unit + 0.055) / 1.055) ** 2.4
}

const light = ([r, g, b]: Rgba): number => 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b)

const contrast = (front: Rgba, back: Rgba): number => {
  const first = light(over(front, back))
  const second = light(back)
  return (Math.max(first, second) + 0.05) / (Math.min(first, second) + 0.05)
}

/** A ground is one surface, or a tint laid over a surface and written as `tint over surface`. */
const ground = (name: string, theme: Theme): Rgba => {
  const [top = '', below] = name.split(' over ')
  const base = colour(`var(--${top})`, theme)
  return below ? over(base, ground(below, theme)) : base
}

const failures = (fronts: string[], grounds: string[], least: number): string[] =>
  themes.flatMap((theme) =>
    fronts.flatMap((front) =>
      grounds.flatMap((back) => {
        const ratio = contrast(colour(`var(--${front})`, theme), ground(back, theme))
        return ratio >= least ? [] : [`${theme}: ${front} on ${back} is ${ratio.toFixed(2)}`]
      }),
    ),
  )

const surfaces = ['canvas', 'panel', 'raised', 'sunken']
const states = ['good', 'bad', 'mid']
const code = ['program', 'flag', 'path', 'string', 'number', 'comment', 'line'].map((name) => `code-${name}`)

const accents = [...tools.matchAll(/\[data-tool='([a-z-]+)'\][^}]*--accent:\s*([^;]+);/g)]

describe('text on the tokens in use', () => {
  test('is at least 4.5 to 1 on every surface', () => {
    const inks = ['fg', 'fg-soft', 'muted', 'brand', ...states, ...code]
    expect(failures(inks, surfaces, 4.5)).toEqual([])
  })

  test('is at least 4.5 to 1 on a hovered or chosen row', () => {
    const grounds = ['wash over panel', 'wash-strong over panel', 'wash over canvas']
    expect(failures(['fg', 'fg-soft', 'muted', ...states], grounds, 4.5)).toEqual([])
  })

  test('keeps a state word readable on the tint of its state', () => {
    for (const state of states)
      expect(failures([state, 'fg'], [`${state}-wash over panel`, `${state}-wash over canvas`], 4.5)).toEqual(
        [],
      )
  })

  test('keeps a lost part readable where it is marked', () => {
    expect(failures(['lost-ink'], ['bad-wash over sunken', 'bad-wash over panel'], 4.5)).toEqual([])
  })

  test('is readable on the main button', () => {
    expect(failures(['brand-ink'], ['brand', 'brand-hover'], 4.5)).toEqual([])
  })
})

describe('bars, dots and the edges of controls', () => {
  test('are readable on the soft ground of each group', () => {
    const tints = ['money', 'time', 'text', 'work'].map((name) => `tint-${name}`)
    expect(failures(['fg', 'fg-soft'], tints, 4.5)).toEqual([])
    expect(failures(['good'], tints, 4.5)).toEqual([])
    expect(failures(['bar-was', 'bar-now'], [...tints, 'card'], 3)).toEqual([])
  })

  test('are at least 3 to 1 against what is behind them', () => {
    const marks = ['bar-was', 'bar-now', 'control-line', 'brand', ...states]
    expect(failures(marks, ['canvas', 'panel'], 3)).toEqual([])
    expect(failures(['bar-was', 'bar-now', ...states], ['track over panel'], 3)).toEqual([])
  })
})

describe('the colour of each tool', () => {
  test('reads as text and as a bar in both themes', () => {
    expect(accents.length).toBeGreaterThan(5)
    for (const [, tool = '', value = ''] of accents) declared.set(`--tool-${tool}`, value)
    const names = accents.map(([, tool]) => `tool-${tool}`)
    expect(failures(names, ['canvas', 'panel'], 4.5)).toEqual([])
    expect(failures(names, ['track over panel'], 3)).toEqual([])
  })
})
