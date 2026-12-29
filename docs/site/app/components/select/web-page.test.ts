import { describe, expect, test } from 'bun:test'
import result from '../../../../../results/work-web-page.json'
import { flavorRows } from '../flavors/rows.ts'
import { kindsAsked, switchOnOf } from '../../../src/data/short-outputs.server.ts'
import { digestOf } from '../summary/data.server.ts'
import { gains } from './gains.server.ts'
import { WEB_PAGE, WEB_PAGE_SAID } from './web-page.ts'

const againstHtml = result.comparisons.find(({ arm, against }) => arm === 'markdown' && against === 'html')
const price = againstHtml?.metrics['cost in dollars']

describe('the web page row', () => {
  test('holds the numbers of the result', () => {
    expect(price?.geomean_change_pct).toBeCloseTo(WEB_PAGE.typical, 1)
    expect(result.title).toContain('web page')
  })

  test('is a call of html-to-markdown, with what was counted', () => {
    const call = gains()?.called.find(({ tool }) => tool === 'html-to-markdown')

    expect(call?.badge.en).toBe('40% cheaper')
    expect(call?.said).toEqual(WEB_PAGE_SAID)
    expect(call?.test?.href).toBe('/ai/flavors/tests/work-web-page')
  })

  test('is no form of ours', () => {
    const digest = digestOf('ai', 'flavors')
    const switchOn = switchOnOf('flavors')
    const rows = digest && switchOn ? flavorRows(digest, switchOn, kindsAsked()) : []

    expect(rows.length).toBeGreaterThan(0)
    expect(rows.map(({ id }) => id)).not.toContain('web page')
    expect(gains()?.own.map(({ id }) => id)).not.toContain('web page')
  })
})
