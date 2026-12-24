import { describe, expect, test } from 'bun:test'
import { excerptOf } from './excerpt.ts'

const text = [{ text: 'one\ntwo\n' }, { text: 'three', lost: ['min'] }, { text: '\nfour\nfive\nsix\n' }]

const read = (lines: { text: string }[][]): string[] =>
  lines.map((line) => line.map((piece) => piece.text).join(''))

describe('excerpt', () => {
  test('starts at the start of a text', () => {
    const out = excerptOf(text, { rows: 2, characters: 100 })
    expect(read(out.lines)).toEqual(['one', 'two'])
    expect(out).toMatchObject({ from: 1, more: true })
  })

  test('starts one line before the first lost fact of the side that is asked for', () => {
    const out = excerptOf(text, { rows: 3, characters: 100, lostIn: 'min' })
    expect(read(out.lines)).toEqual(['two', 'three', 'four'])
    expect(out.from).toBe(2)
  })

  test('cuts a long line at the room that is left and says that the text goes on', () => {
    const out = excerptOf([{ text: 'x'.repeat(50) }], { rows: 8, characters: 10 })
    expect(read(out.lines)).toEqual([`${'x'.repeat(10)}…`])
    expect(out.more).toBe(true)
  })

  test('says that nothing more follows when the whole text is shown', () => {
    expect(excerptOf([{ text: 'a\nb' }], { rows: 8, characters: 100 }).more).toBe(false)
  })
})
