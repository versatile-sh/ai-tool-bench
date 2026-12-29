import { expect, setDefaultTimeout, test } from 'bun:test'
import { CALLS } from '../../../src/data/select-calls.server.ts'
import { best } from '../best/data.server.ts'
import { homeData } from '../home/data.server.ts'
import { share } from '../score/words.ts'
import { select } from './data.server.ts'
import { callOfTool } from './tool-call.server.ts'

setDefaultTimeout(300_000)

const rows = select()?.rows ?? []
const LOSES = { en: /something gets lost|\bloses\b/, 'pt-br': /algo se perde|\bperde\b/ }
const tools = [...new Set(CALLS.flatMap(({ tool }) => tool ?? []))]

test('no call is off for a loss where its own test lost nothing', () => {
  const wrong = rows.filter(({ reason, loses }) => reason === 'no-quality' && loses?.en === 'nothing is lost')
  expect(wrong.map(({ id }) => id)).toEqual([])
})

test('a tool is said to lose something only where one of its tests counted a loss', () => {
  const wrong = tools.filter((tool) => {
    const own = rows.filter((row) => row.tool === tool)
    const counted = own.some(({ loses }) => loses && loses.en !== 'nothing is lost')
    const why = callOfTool(tool)?.why
    return !counted && (LOSES.en.test(why?.en ?? '') || LOSES['pt-br'].test(why?.['pt-br'] ?? ''))
  })
  expect(wrong).toEqual([])
})

test('a tool that is proven dearer says so with the number of its own page; Setsuzoku makes the calls and has none', () => {
  const dearer = homeData().tools.filter(
    ({ tool, answer }) =>
      tool !== 'setsuzoku' && answer.main === 'price' && answer.proven && answer.change > 0,
  )
  expect(dearer.length).toBeGreaterThan(0)
  expect(dearer.map(({ tool }) => [tool, callOfTool(tool)?.why?.en])).toEqual(
    dearer.map(({ tool, answer }) => [tool, `Whole jobs cost ${share('en', answer.change)} more with it.`]),
  )
})

test('a call and the benchmark never give two reasons, except where another way of ours comes first', () => {
  const chosen = new Map<string, string>(
    (best()?.jobs ?? []).flatMap((job) =>
      job.rows.map(({ choice }) => [`${choice.test} ${choice.side}`, choice.reason] as const),
    ),
  )
  const apart = rows.filter(({ from = '', kind, reason }) => {
    const other = chosen.get(from)
    return other !== undefined && !kind && reason !== 'taken' && reason !== other
  })
  expect(apart.map(({ id, reason }) => [id, reason])).toEqual([])
})
