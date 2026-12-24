import { describe, expect, test } from 'bun:test'
import { Glob } from 'bun'
import { join } from 'node:path'

const root = join(import.meta.dir, '..')
const sheets = [...new Glob('**/*.css').scanSync(root)]
const css = await Promise.all(sheets.map((path) => Bun.file(join(root, path)).text()))
const rules = css.join('\n').matchAll(/([^{}]*\[data-chance[^{}]*)\{([^{}]*)\}/g)
const tones = [...rules].flatMap(([, , body = '']) =>
  Array.from(body.matchAll(/--(?:win|lose)\s*:\s*([^;]+);/g)),
)

describe('a difference that may be chance', () => {
  test('has the colour of what is not proven, never green or red', () => {
    expect(tones.map(([, value]) => value)).toEqual(['var(--unknown)', 'var(--unknown)'])
  })
})
