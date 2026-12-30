import { describe, expect, test } from 'bun:test'
import { withBox } from './motion.tsx'

type Fake = { display: string; parentElement: Fake | null }

const around = (display: string, parentElement: Fake | null = null): Fake => ({ display, parentElement })

describe('the element that is watched to see a bar', () => {
  test('is the next one with a box, or a bar below the fold never appears', () => {
    const picture = around('grid')
    const cell = around('contents', around('contents', picture))
    expect(withBox(cell, ({ display }) => display)).toBe(picture)
  })

  test('is the element itself where it has a box', () => {
    const cell = around('grid', around('block'))
    expect(withBox(cell, ({ display }) => display)).toBe(cell)
  })
})
