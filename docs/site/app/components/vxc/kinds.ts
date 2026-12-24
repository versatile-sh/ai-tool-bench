import type { Words } from '../../../src/data/status.ts'
import type { Compared, End } from './data.server.ts'

/** The repositories that ended the same way. The code of the broken ones does not build on the test machine. */
export type Kind = {
  end: End
  broken: boolean
  name: Words
  rows: Compared[]
  parts: { says: Words; rows: Compared[] }[]
}

/** Whether a linter reported a build error, so that both lists hold build errors instead of findings. */
export const isBroken = ({ errors }: Compared): boolean => errors !== undefined && errors[0] + errors[1] > 0

const words = (en: string, pt: string): Words => ({ en, 'pt-br': pt })

const NOTHING = words('with nothing to compare', 'sem nada para comparar')
const FOUND = words('with findings', 'com avisos')
const CLEAN = words('where both find nothing', 'em que os dois não acham nada')

function lineOf(end: End, broken: boolean, count: number, all: boolean): Words {
  if (end === 'nothing') return NOTHING
  const one = count === 1
  if (broken) {
    const [en, pt] = one ? ['does not build', 'não compila'] : ['do not build', 'não compilam']
    return end === 'equal'
      ? words(`${en}: equal too`, `${pt}: ${one ? 'igual' : 'iguais'} também`)
      : words(`${en}: other build errors`, `${pt}: outros erros de compilação`)
  }
  const [en, pt] = one ? ['builds', 'compila'] : ['build', 'compilam']
  if (end === 'different') return words(`${en}: other findings`, `${pt}: outros avisos`)
  return all && !one
    ? words(`${en}: all equal`, `${pt}: todos iguais`)
    : words(`${en}: equal`, `${pt}: ${one ? 'igual' : 'iguais'}`)
}

/** How one repository ended, in two or three words. */
export function nameOf(row: Compared): Words {
  if (row.end === 'nothing') return words('nothing to compare', 'nada para comparar')
  if (isBroken(row))
    return row.end === 'equal'
      ? words('same build errors', 'mesmos erros de compilação')
      : words('other build errors', 'outros erros de compilação')
  return row.end === 'equal'
    ? words('same findings', 'mesmos avisos')
    : words('other findings', 'outros avisos')
}

const saysOf = ({ note, findings }: Compared): Words => note ?? (findings?.[0] ? FOUND : CLEAN)

function partsOf(rows: Compared[]): Kind['parts'] {
  const parts = new Map<string, Kind['parts'][number]>()
  for (const row of rows) {
    const says = saysOf(row)
    const part = parts.get(says.en) ?? { says, rows: [] }
    part.rows.push(row)
    parts.set(says.en, part)
  }
  return [...parts.values()]
}

const ORDER: [End, boolean][] = [
  ['equal', false],
  ['different', false],
  ['equal', true],
  ['different', true],
  ['nothing', false],
]

/** The lines of the card, those whose code builds first. A line without a repository is left out. */
export function kindsOf(rows: Compared[]): Kind[] {
  const all = rows.every((row) => row.end !== 'different' || isBroken(row))
  return ORDER.flatMap(([end, broken]) => {
    const some = rows.filter((row) => row.end === end && isBroken(row) === broken)
    return some.length > 0
      ? [{ end, broken, name: lineOf(end, broken, some.length, all), rows: some, parts: partsOf(some) }]
      : []
  })
}

const sum = (rows: Compared[], pick: (row: Compared) => number | undefined): number =>
  rows.reduce((total, row) => total + (pick(row) ?? 0), 0)

/** The repositories whose code builds: how many there are, how many are equal, and the findings in one and in both lists. */
export function builtOf(rows: Compared[]) {
  const built = rows.filter((row) => row.end !== 'nothing' && !isBroken(row))
  return {
    all: built.length,
    equal: built.filter(({ end }) => end === 'equal').length,
    findings: sum(built, ({ findings }) => findings?.[0]),
    shared: sum(built, ({ both }) => both),
  }
}
