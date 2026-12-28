import type { Words } from '../../../src/data/status.ts'
import type { CallRow, PastedRow, Select } from './data.server.ts'
import { PASTED } from './words.ts'

/** One thing that comes in, with the one call that says most about it. */
export type Case = {
  id: string
  pasted: boolean
  /** Its name among the choices, and what stands under "Claude runs" or "You paste". */
  name: Words
  what: Words
  row: CallRow
}

const COMMANDS = 4
const TEXTS = 2

/** The call that explains the decision: one that is on, then one that asks, then any tool that was tried. */
const telling = (rows: CallRow[]): CallRow | undefined =>
  rows.find(({ standing }) => standing === 'on') ??
  rows.find(({ standing, tool }) => standing === 'asks' && tool) ??
  rows.find(({ tool, brief }) => tool && brief) ??
  rows.find(({ brief }) => brief)

const nameOf = ({ job = '', text }: PastedRow): Words => PASTED[job]?.one ?? text

/** The choices of the picture: what is on first, then commands, then pasted texts, each once. */
export function casesOf({ examples, pasted }: Pick<Select, 'examples' | 'pasted'>): Case[] {
  const texts = [...new Set(pasted.map((row) => nameOf(row).en))]
  const asked = pasted.some(({ standing }) => standing === 'asks')
  const commands = examples.flatMap(({ id, typed, rows }): Case[] => {
    const row = telling(rows)
    return row && !(asked && row.standing === 'asks')
      ? [{ id, pasted: false, name: typed, what: typed, row }]
      : []
  })
  const given = texts.flatMap((id): Case[] => {
    const rows = pasted.filter((row) => nameOf(row).en === id)
    const row = telling(rows)
    const [first] = rows
    return row && first ? [{ id, pasted: true, name: nameOf(first), what: first.text, row }] : []
  })
  const shown = [...commands.slice(0, COMMANDS), ...given.slice(0, TEXTS)]
  const isOn = ({ row }: Case) => row.standing === 'on'
  return [...shown.filter(isOn), ...shown.filter((one) => !isOn(one))]
}
