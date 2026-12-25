import { describe, expect, test } from 'bun:test'
import type { Answer } from '../../../src/data/scorecard.ts'
import { chipsOf, type Noted } from './chips.ts'

const read = (loss: number): Answer => ({
  main: 'read',
  change: -70,
  proven: true,
  failed: false,
  lost: true,
  loss,
})

const texts = (noted: Noted): string[] => chipsOf('en', noted).map(({ text }) => text)

describe('the chips under a headline', () => {
  test('are none where nothing changes how the headline reads', () => {
    expect(chipsOf('en', { jobsWorse: 0 })).toEqual([])
  })

  test('count the jobs that did worse and the sessions that used the tool', () => {
    expect(texts({ jobsWorse: 1, seen: [21, 130] })).toEqual(['1 job worse', 'used in 21 of 130'])
    expect(chipsOf('pt-br', { jobsWorse: 3 }).map(({ text }) => text)).toEqual(['3 tarefas piores'])
  })

  test('name what a shorter output lost', () => {
    const [chip] = chipsOf('en', { jobsWorse: 0, answer: read(0.078), kept: 'errors' })

    expect(chip).toMatchObject({ id: 'answer' })
    expect(chip?.text).toContain('errors')
  })

  test('are two at most, the one that weighs most first', () => {
    const noted: Noted = { jobsWorse: 2, answer: read(0.5), seen: [21, 130] }

    expect(chipsOf('en', noted).map(({ id }) => id)).toEqual(['worst', 'answer'])
  })
})
