import { CEILINGS, readCeilings, type Ceiling } from './ceilings.ts'
import { NAMED_LOSS, readChoices, type Choices } from './choices.ts'
import { dataVersion, readDocument } from './store.server.ts'

const FILE = 'results/best.json'

type Decided = { version: string; table: Choices | undefined; ceilings: Ceiling[] }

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
    known = { version, table: readChoices(valueOf(FILE)), ceilings: readCeilings(valueOf(CEILINGS)) }
  return known
}

/** The table of the benchmark that says which tool to call for which job; nothing before it is written. */
export const choiceTable = (): Choices | undefined => decided().table

/** Whether the tool saves in this test only with a text that loses named things. */
export const losesNamed = (test: string, tool: string): boolean =>
  choiceTable()?.choices.some(
    (one) => one.reason === NAMED_LOSS && one.tool === tool && (one.test === test || one.wholeJobs === test),
  ) === true

/** How much a whole job can save at most, for each recording that was counted; empty before one is. */
export const ceilings = (): Ceiling[] => decided().ceilings
