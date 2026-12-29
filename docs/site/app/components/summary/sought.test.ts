import { describe, expect, test } from 'bun:test'
import { caseOf } from '../../../src/data/store.server.ts'
import { PROGRAM_ID } from '../../../src/data/program.ts'
import { suiteById } from '../../../src/suites.ts'
import { digestOf } from './data.server.ts'

const suite = suiteById('ai')
const digest = digestOf('ai', PROGRAM_ID)
const entry = suite && caseOf(suite, 'holes', PROGRAM_ID)

describe('the test about holes on the page of our program', () => {
  test('says what was repaired and what that does not show', () => {
    const said = digest?.answers.find(({ id }) => id === 'holes')?.sought
    const right = entry?.standings.map(({ quality }) => quality['services with nothing left to repair'])
    const [without, own] = (right ?? []).map((one) => `${one?.passed} of ${one?.total}`)

    expect(said?.title.en).toContain(`${own} services had none left, against ${without} without it`)
    expect(said?.more[0]?.en).toStartWith('It does not show that Claude finds more.')
  })

  test('has the proven price of the recording', () => {
    const { change = 0, proven } = digest?.answers.find(({ id }) => id === 'holes')?.answer ?? {}

    expect(proven).toBe(true)
    expect(digest?.answers.find(({ id }) => id === 'holes')?.sought?.more[1]?.en).toContain(
      `${Math.round(change)}% more expensive`,
    )
  })

  test('is no advice against the tool, and does not lead its page', () => {
    expect(digest?.answers.at(0)?.id).not.toBe('holes')
    expect(digest?.advice.leave?.kind).not.toBe('dearer')
  })
})
