import { CEILINGS, readCeilings, type Ceiling } from './ceilings.ts'
import { readChoices, type Choices } from './choices.ts'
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

/** How much a whole job can save at most, for each recording that was counted; empty before one is. */
export const ceilings = (): Ceiling[] => decided().ceilings
