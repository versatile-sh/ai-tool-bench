import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { howData } from './how.server.ts'

setDefaultTimeout(300_000)

const listed = howData('evals', undefined)
const keys =
  listed?.tab === 'evals' ? listed.evals.kinds.flatMap(({ entries }) => entries.map(({ id }) => id)) : []

describe('a test on the How page, in Portuguese', () => {
  test.each(keys)('%s: no sentence about it is left in English', (key) => {
    const data = howData('evals', key)
    const opened = data?.tab === 'evals' ? data.evals.opened : undefined
    expect(opened).toBeDefined()
    const said = [
      opened?.question,
      opened?.how,
      opened?.open,
      opened?.judge,
      opened?.tasks,
      opened?.runs,
    ].flatMap((words) => (words && words.en !== '' ? [words] : []))
    expect(said.filter((words) => words['pt-br'] === words.en)).toEqual([])
  })
})
