import { scoreOf, type Example, type Score } from '../../app/components/score/data.server.ts'
import { NAMES, valueOf } from '../../app/components/score/words.ts'
import { evalOf } from '../data/evals.server.ts'
import type { MeasureId } from '../data/scorecard.ts'
import { int, percent } from '../format.ts'
import { JOBS, KINDS as FACTS } from '../i18n/asked.ts'
import type { Reader } from './reader.ts'

const cell = (text: string): string => text.replaceAll('|', '\\|').replace(/\s+/g, ' ').trim()

const tableOf = (head: string[], rows: string[][]): string =>
  [head, head.map(() => '---')]
    .concat(rows)
    .map((cells) => `| ${cells.join(' | ')} |`)
    .join('\n')

/** What one example lost, as its row on the page says it. */
function lostOf({ language, say, of }: Reader, { kept, lost }: Example): string {
  if (!kept) return say('not counted', 'não contado')
  if (!lost || lost.length === 0) return say('nothing', 'nada')
  return lost
    .map(([kind, gone, wanted]) => {
      const name = FACTS[kind]?.[language][wanted === 1 ? 0 : 1] ?? say('facts', 'fatos')
      return `${of(gone, wanted)} ${name}`
    })
    .join(', ')
}

function textRows(reader: Reader, proofs: Example[]): string {
  const { language, say } = reader
  return tableOf(
    [
      say('Example', 'Exemplo'),
      say('Without', 'Sem'),
      say('With', 'Com'),
      say('Change', 'Mudança'),
      say('Lost', 'Perdido'),
    ],
    proofs.map((proof) => [
      cell(proof.job),
      int(language, proof.value[0]),
      int(language, proof.value[1]),
      percent(language, proof.change),
      lostOf(reader, proof),
    ]),
  )
}

const MORE: MeasureId[] = ['reasoned', 'requests']

/** Whole jobs by what their page compares; a cell holds the value without the tool and the one with it. */
function jobRows(reader: Reader, { proofs, checkOfRows, time = 'total' }: Score): string {
  const { language, say, of } = reader
  const missing = say('not measured', 'não medido')
  const pair = (id: MeasureId, values?: [number, number]): string =>
    values ? values.map((value) => valueOf(language, id, { value })).join(' → ') : missing
  const measured = [time, ...MORE].filter((id) =>
    proofs.some(({ measures }) => measures?.some((one) => one.id === id)),
  )
  const checked = proofs.some(({ right }) => right)
  const nameOf = ({ asks, job }: Example): string => {
    const asked = asks === undefined ? undefined : JOBS[asks]?.[language]
    return cell(asked ? `${asked} · ${job}` : job)
  }
  return tableOf(
    [
      say('Job, without → with', 'Tarefa, sem → com'),
      NAMES.price[language],
      say('Change of the price', 'Mudança do preço'),
    ].concat(
      checked ? NAMES[checkOfRows === 'facts' ? 'factsAnswer' : 'right'][language] : [],
      measured.map((id) => NAMES[id][language]),
    ),
    proofs.map((proof) =>
      [nameOf(proof), pair('price', proof.value), percent(language, proof.change)].concat(
        checked ? (proof.right?.map(({ passed, total }) => of(passed, total)).join(' → ') ?? missing) : [],
        measured.map((id) => pair(id, proof.measures?.find((one) => one.id === id)?.value)),
      ),
    ),
  )
}

/** Every example of a test in a table, the same rows as on its page. */
export function examplesTable(reader: Reader, tool: string, test: string): string | undefined {
  const meta = evalOf(test, tool)
  const score = meta && scoreOf(meta)
  if (!score || score.proofs.length === 0) return undefined
  return score.card.model ? jobRows(reader, score) : textRows(reader, score.proofs)
}
