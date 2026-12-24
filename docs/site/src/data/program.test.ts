import { describe, expect, test } from 'bun:test'
import { loader } from '../../app/routes/moved.ts'
import { full } from '../machine/origin.ts'
import { languages } from '../languages.ts'
import { PROGRAM_PAGE, PROGRAM_PAGES_BEFORE } from './program.ts'

describe('the address of the page about our own program', () => {
  test('takes the place of each earlier one for good, in every language', () => {
    for (const { prefix } of languages)
      for (const old of PROGRAM_PAGES_BEFORE) {
        const url = new URL(full(`${prefix}${old}`))
        const { status, headers } = loader({ url })
        expect([status, headers.get('location')]).toEqual([301, `${prefix}${PROGRAM_PAGE}`])
      }
  })

  test('is never one of the earlier ones', () => {
    expect(PROGRAM_PAGES_BEFORE).not.toContain(PROGRAM_PAGE)
  })
})
