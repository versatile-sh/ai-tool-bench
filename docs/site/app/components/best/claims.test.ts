import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { evalList } from '../../../src/data/evals.server.ts'
import { fiveOfTest } from '../five/data.server.ts'
import { sentencesOf } from '../five/words.ts'
import { choiceRows, heldIn } from './data.server.ts'

setDefaultTimeout(300_000)

const rows = [...choiceRows().values()]
const on = rows.filter((row) => row.on)

/** What a sentence can say about time, without the time that it names as not counted. */
const TIME = /\b(time|slower|faster|wait|tempo|lent[ao]s?|rápid[ao]s?|espera)\b/iu
const RIGHT = /stay as good|continuam tão boas/u

describe('what the page claims about a proven way', () => {
  test('says nothing of time, which its proof does not hold', () => {
    expect(on.length).toBeGreaterThan(0)
    const said = on.flatMap(({ why }) =>
      Object.values(why).map((text) => text.replace(/(Not counted|Fora da conta): .*$/u, '')),
    )
    expect(said.filter((text) => TIME.test(text))).toEqual([])
  })

  test('says that jobs stay as good exactly where the results prove it', () => {
    for (const { why, choice } of on)
      for (const text of Object.values(why)) expect(RIGHT.test(text)).toBe(heldIn(choice))
  })

  test('calls the work of a way that is not on as good only where the results prove it', () => {
    const said = rows.filter(
      (row) => !row.on && /the work stays as good|these jobs still pass/u.test(row.why.en),
    )
    expect(said.filter(({ choice }) => !heldIn(choice)).map(({ choice }) => choice.test)).toEqual([])
  })

  test('has whole jobs behind it that are proven to stay as good', () => {
    expect(on.filter(({ choice }) => !heldIn(choice)).map(({ choice }) => choice.test)).toEqual([])
  })
})

describe('what a strip claims', () => {
  test('is that something stayed as good only where that is proven', () => {
    const wrong = evalList().flatMap(({ id, tool }) => {
      const five = fiveOfTest(id, tool)
      if (!five) return []
      const said = sentencesOf('en', five, tool).join(' ')
      const work = five.cells.find((cell) => cell.id === 'right' || cell.id === 'factsRead')
      return /stay as good\.|Nothing is lost/.test(said) &&
        work?.state !== 'held' &&
        !said.includes('only once')
        ? [`${tool}/${id}`]
        : []
    })
    expect(wrong).toEqual([])
  })

  test('is a change of the wait only where that is proven', () => {
    const wrong = evalList().flatMap(({ id, tool }) => {
      const five = fiveOfTest(id, tool)
      const wait = five?.cells.find((cell) => cell.id === 'wait')
      const said = five ? sentencesOf('en', five, tool).join(' ') : ''
      return said.includes('you wait') && !['better', 'worse', 'doubt'].includes(wait?.state ?? '')
        ? [`${tool}/${id}`]
        : []
    })
    expect(wrong).toEqual([])
  })
})
