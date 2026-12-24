import { describe, expect, it } from 'bun:test'
import { runInNewContext } from 'node:vm'
import { stylesAgainScript } from './styles-again.ts'

type Listener = (event: { target: unknown }) => void

function link(rel: string) {
  let asked = 0
  return {
    rel,
    get asked() {
      return asked
    },
    get href() {
      return '/assets/root.css'
    },
    set href(_: string) {
      asked += 1
    },
  }
}

function fail(target: unknown, times: number): void {
  const listeners: Listener[] = []
  runInNewContext(stylesAgainScript, {
    addEventListener: (_: string, listener: Listener) => listeners.push(listener),
    setTimeout: (later: () => void) => later(),
  })
  for (let n = 0; n < times; n++) for (const listener of listeners) listener({ target })
}

describe('a stylesheet that the network dropped', () => {
  it('is asked for again', () => {
    const sheet = link('stylesheet')
    fail(sheet, 1)
    expect(sheet.asked).toBe(1)
  })

  it('is given up after four more tries', () => {
    const sheet = link('stylesheet')
    fail(sheet, 9)
    expect(sheet.asked).toBe(4)
  })

  it('is the only thing that is asked for again', () => {
    const icon = link('icon')
    fail(icon, 3)
    fail(globalThis, 1)
    expect(icon.asked).toBe(0)
  })
})
