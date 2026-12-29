import { describe, expect, test } from 'bun:test'
import { bareColoursIn } from './bare-colours.ts'

const row = (inside: string) => bareColoursIn(`<main><ul><li><b>logzip</b>${inside}</li></ul></main>`)
const state = (tone: string, words: string) => `<span data-tone="${tone}">${words}</span>`

const table = (above: string, told: string) =>
  bareColoursIn(
    `<section><h3><small id="why">${above}</small></h3><table${told}><tr><th>Mean</th><td>${state('even', '4.8% fewer steps')}</td></tr></table></section>`,
  )

const key = (words: string, more = '') => `<ul data-key="colours"${more}><li>${words}</li></ul>`

describe('a coloured number', () => {
  test('needs a reason beside it when the colour says another thing', async () => {
    expect(await row(state('bad', '10% cheaper'))).toEqual([
      { tone: 'bad', number: '10% cheaper', row: 'logzip 10% cheaper' },
    ])
    expect(await row(state('bad', '−58%'))).toHaveLength(1)
    expect(await row(state('even', '2,1% mais barata'))).toHaveLength(1)
    expect(await row(state('good', '12% more expensive'))).toHaveLength(1)
  })

  test('is fine when its row says why, in both languages', async () => {
    expect(await row(`${state('bad', '10% cheaper')}<em>but 114 right against 118</em>`)).toEqual([])
    expect(await row(`${state('bad', '10% mais barata')}<em>mas 114 certas contra 118</em>`)).toEqual([])
    expect(await row(`${state('even', '2.1% less')}<small>−5% to +1%</small>`)).toEqual([])
  })

  test('is fine when it says that something may go wrong or is cut', async () => {
    const reasons = [
      'Saves, but may make more mistakes',
      'Economiza, mas pode errar mais',
      'some times cut in the middle',
      'algumas horas cortadas no meio',
    ]
    const found = await Promise.all(
      reasons.map((why) => row(`${state('even', '−41%')}<small>${why}</small>`)),
    )
    expect(found.flat()).toEqual([])
  })

  test('is explained in a table by the words that the table names as its description', async () => {
    const tie = ' aria-describedby="why"'
    expect(await table('a typical job: −5% to +1%', tie)).toEqual([])
    expect(await table('a typical job: −5% to +1%', '')).toHaveLength(1)
    expect(await table('Price', tie)).toHaveLength(1)
    expect(await table('<span class="p-hidden">may be chance</span>', tie)).toHaveLength(1)
  })

  test('is explained by the key of its own panel, when it is yellow and the key is seen', async () => {
    const panel = (tone: string, below: string, after = '') =>
      bareColoursIn(
        `<main><aside><ul><li>${state(tone, '10% less')}</li></ul>${below}</aside>${after}</main>`,
      )
    expect(await panel('even', key('may be luck'))).toEqual([])
    expect(await panel('even', key('pode ser sorte'))).toEqual([])
    expect(await panel('bad', key('may be luck'))).toHaveLength(1)
    expect(await panel('even', key('proven'))).toHaveLength(1)
    expect(await panel('even', key('may be luck', ' class="p-hidden"'))).toHaveLength(1)
    expect(await panel('even', '<p>may be luck</p>')).toHaveLength(1)
    expect(await panel('even', '', key('may be luck'))).toHaveLength(1)
    expect(await panel('even', '', `<aside>${key('may be luck')}</aside>`)).toHaveLength(1)
    expect(await row(`${state('even', '10% less')}${key('may be luck')}`)).toHaveLength(1)
  })

  test('is not explained by words that only a screen reader gets', async () => {
    expect(await row(`${state('bad', '−58%')}<span class="p-hidden">, loses something</span>`)).toHaveLength(
      1,
    )
  })

  test('is not looked for in a closed part, but in the line that opens it', async () => {
    const part = `<details><summary>${state('bad', '9% cheaper')}</summary>${state('bad', '10% cheaper')}</details>`
    expect((await bareColoursIn(part)).map(({ number }) => number)).toEqual(['9% cheaper'])
  })

  test('explains itself when number and colour agree, or when it is tiny', async () => {
    expect(await row(state('good', '32% cheaper') + state('bad', '19% more expensive'))).toEqual([])
    expect(await row(state('even', '0.7% cheaper') + state('bad', '4 fewer right'))).toEqual([])
  })
})
