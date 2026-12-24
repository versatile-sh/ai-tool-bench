import { describe, expect, test } from 'bun:test'
import { seenOf } from './seen.ts'

describe('seenOf', () => {
  describe('when a saving is not proven', () => {
    const words = seenOf({ visible: -35.4, verdict: 'not proven' })

    test('names the saving that the test could have proven', () => {
      expect(words?.en).toStartWith('A test of this size would prove a saving of 35% or more')
      expect(words?.['pt-br']).toContain('uma economia de 35% ou mais')
    })
  })

  describe('when higher is better', () => {
    test('speaks of a gain', () => {
      expect(seenOf({ visible: 12, verdict: 'not proven' })?.['pt-br']).toContain('um ganho de 12% ou mais')
    })
  })

  describe('with a proven result', () => {
    test('says nothing', () => {
      expect(seenOf({ visible: -35, verdict: 'improves' })).toBeUndefined()
    })
  })

  describe('without the value', () => {
    test('says nothing', () => {
      expect(seenOf({ verdict: 'not proven' })).toBeUndefined()
    })
  })
})
