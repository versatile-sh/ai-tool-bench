import { describe, expect, test } from 'bun:test'
import { gaugeAt } from '../../../src/gauge.ts'
import { angleOf, restOf, SWING, swingAt } from './swing.ts'

const sweptAt = (angle: number): number[] =>
  gaugeAt(angle, { since: 90 }).ticks.flatMap(({ passed }, at) => (passed ? [at * 15] : []))

describe('the needle of the home', () => {
  test('stands upright for no change and leans right for a saving, within what the person can reach', () => {
    expect([angleOf(0), angleOf(-50), angleOf(100), angleOf(-300)]).toEqual([90, 115, 40, 140])
  })

  test('walks from one value to the next and rests exactly on it', () => {
    const from = restOf(130, true)
    expect(swingAt(0, from, 90, true).angle).toBe(130)
    expect(swingAt(SWING / 8, from, 90, true).pose.stride).toBeGreaterThan(0.5)
    expect(swingAt(SWING, from, 90, true)).toEqual(restOf(90, true))
  })

  test('shakes and leaves the person leaning when the change is not proven', () => {
    const from = restOf(130, true)
    expect(swingAt(SWING / 8, from, 90, false).angle).toBeGreaterThan(
      swingAt(SWING / 8, from, 90, true).angle,
    )
    expect(swingAt(SWING, from, 90, false)).toEqual({ angle: 90, pose: { stride: 0, strain: 1 } })
  })

  test('moves for no longer than a change of state may take', () => {
    expect(SWING).toBeLessThanOrEqual(300)
  })

  test('colours the ticks between no change and the needle, on the side that it went', () => {
    expect([sweptAt(136), sweptAt(118), sweptAt(62), sweptAt(90)]).toEqual([
      [90, 105, 120],
      [90, 105],
      [75, 90],
      [90],
    ])
  })

  test('keeps the feet of the logo where they were when nobody steps or strains', () => {
    expect(gaugeAt(68, { stride: 0, strain: 0 })).toEqual(gaugeAt(68))
    expect(gaugeAt(68, { stride: 1 }).feet).not.toEqual(gaugeAt(68).feet)
  })
})
