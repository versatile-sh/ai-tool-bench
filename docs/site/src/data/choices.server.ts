import { CEILINGS, readCeilings, type Ceiling } from './ceilings.ts'
import { NAMED_LOSS, readChoices, type Choices } from './choices.ts'
import { readStartPrices, START_PRICES, type StartPrices } from './start-prices.ts'
import { dataVersion, readDocument } from './store.server.ts'

const FILE = 'results/best.json'

type Decided = {
  version: string
  table: Choices | undefined
  ceilings: Ceiling[]
  starts: StartPrices[]
}

let known: Decided | undefined

function valueOf(file: string): unknown {
  try {
    const text = readDocument(file)
    return text === undefined ? undefined : JSON.parse(text)
  } catch (error) {
    console.warn(`bench: ${file} could not be read: ${String(error)}`)
    return undefined
  }
}

function decided(): Decided {
  const version = dataVersion()
  if (known?.version !== version)
    known = {
      version,
      table: readChoices(valueOf(FILE)),
      ceilings: readCeilings(valueOf(CEILINGS)),
      starts: readStartPrices(valueOf(START_PRICES)),
    }
  return known
}

/** The table of the benchmark that says which tool to call for which job; nothing before it is written. */
export const choiceTable = (): Choices | undefined => decided().table

/** Whether the tool saves in this test only with a text that loses named things. */
export const losesNamed = (test: string, tool: string): boolean =>
  [...(choiceTable()?.choices ?? []), ...(choiceTable()?.pasted ?? [])].some(
    (one) => one.reason === NAMED_LOSS && one.tool === tool && (one.test === test || one.wholeJobs === test),
  )

/** Set where the tool saves in this test and the joint correction over all questions does not rule out luck. */
export function luckOf(test: string, tool: string): { p: number; questions: number } | undefined {
  const table = choiceTable()
  const rows = [...(table?.choices ?? []), ...(table?.pasted ?? [])].filter(
    (one) => one.tool === tool && (one.test === test || one.wholeJobs === test),
  )
  if (!table || rows.some((one) => one.on)) return undefined
  const found = rows.flatMap((one) => (one.reason === 'luck' && one.luck !== undefined ? [one.luck] : []))
  return found.length > 0 ? { p: Math.max(...found), questions: table.questions } : undefined
}

/** How much a whole job can save at most, for each recording that was counted; empty before one is. */
export const ceilings = (): Ceiling[] => decided().ceilings

/** The simpler way that a tool is not proven to beat in a test, by the name of its side. */
export const behindIn = (test: string, tool: string): string | undefined => {
  const table = choiceTable()
  return table?.choices
    .concat(table.pasted)
    .find((one) => one.reason === 'simpler-way' && one.test === test && one.tool === tool)?.behind
}

/** What the smaller starts of Claude Code cost beside the usual one, by how much of the start the cache holds. */
export const startPrices = (): StartPrices[] => decided().starts
