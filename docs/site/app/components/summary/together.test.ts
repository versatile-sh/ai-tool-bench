import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../../../src/root.ts'
import { digestOf } from './data.server.ts'

const page = readFileSync(join(dataRoot(), 'sessions/short-replies/README.md'), 'utf8')
const { together, fives = [], sides = [] } = digestOf('ai', 'caveman') ?? {}

describe('the page of caveman', () => {
  test('begins with the time over both parts, as the page of the test has it', () => {
    expect(page).toContain('typically 17.5% faster')
    expect(together?.title.en).toContain('typically 17.5% faster')
    expect(together?.title['pt-br']).toContain('17,5% mais rápida')
  })

  test('has the right jobs of the page of the test', () => {
    expect(page).toContain('163 of 192 jobs were right with it, and 165 without')
    expect(together?.more[0]?.en).toContain('163 of 192 jobs were right with caveman, and 165 without it')
  })

  test('says of the services that nobody had asked about their quality before', () => {
    const five = fives.find(({ id }) => id === 'short-replies-services')?.five
    const right = five?.cells.find(({ id }) => id === 'right')

    expect(right).toMatchObject({ state: 'open', unasked: true })
    expect(five?.right?.en).toBe('Services with nothing left to repair')
    expect(
      sides.find(({ id }) => id === 'short-replies-services')?.list.map(({ right: jobs }) => jobs),
    ).toEqual([undefined, undefined])
  })
})
