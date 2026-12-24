import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { evalList } from '../../../src/data/evals.server.ts'
import { toolProof } from './data.server.ts'

setDefaultTimeout(300_000)

describe('the sentence on independent items, on the Portuguese page', () => {
  test.each(evalList())('$tool $id: it is not left in English', ({ suite, tool, id }) => {
    const said = toolProof(suite, tool, id)?.independent
    expect(said && said['pt-br'] === said.en ? said.en : undefined).toBeUndefined()
  })
})

describe('the limits of a test', () => {
  test.each(evalList())('$tool $id: no side is called by its id', ({ suite, tool, id }) => {
    const said = toolProof(suite, tool, id)?.limits
    const ids = /(?<![\w-])(?:no-tool|other-note|no-indent|same-length) \d/
    expect([said?.en, said?.['pt-br']].filter((text) => text && ids.test(text))).toEqual([])
  })
})
