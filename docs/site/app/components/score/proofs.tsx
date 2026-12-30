import { useLocation, useSearchParams } from 'react-router'
import { unchangedWords } from '../../../src/data/counted.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { toneOfProof } from '../../../src/data/tone.ts'
import {
  firstSort,
  sorted,
  sortOf,
  spreadOf,
  unchanged,
  type Column,
  type Proof,
} from '../../../src/data/proofs.ts'
import { int, percent } from '../../../src/format.ts'
import { isFilled } from '../../../src/data/scorecard.ts'
import { JOBS, KINDS } from '../../../src/i18n/asked.ts'
import { CommandLine } from '../../figures/code.tsx'
import { Fold } from '../../figures/fold.tsx'
import { glide } from '../../figures/motion.tsx'
import { State } from '../../figures/state.tsx'
import { Tabs } from '../../figures/tabs.tsx'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { Example, Score } from './data.server.ts'
import { SortChoice, useAsked } from './heads.tsx'
import { averageOf, type JobColumn, type Told } from './job-cells.tsx'
import { Bars, FIRST, Jobs, Legend } from './jobs.tsx'
import { Outputs, usePair } from './opened.tsx'
import { valueOf } from './words.ts'

/** The sides that only show whether an effect is real; the choice among them stands in the details. */
const CONTROLS = new Set(['does-nothing', 'one-sentence', 'other-note', 'same-length'])

/** The heads under which examples that came out the same are folded away; under another one they would hide. */
const FOLDING = new Set<Column>(['price', 'change', 'lost'])

type Columns = {
  main: 'read' | 'price'
  lost: boolean
  /** Whether what was lost is said kind by kind, and not only in the one noun of the test. */
  kinds: boolean
  check?: 'right' | 'facts'
  /** The columns of whole jobs; a test of single steps has none. */
  job?: Told
  noun: string
  /** What the rows are, where each is named by what one same command ran on. */
  folders?: string
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

function titleOf(proof: Proof, language: ReturnType<typeof useLanguage>['language']): string {
  const asks = proof.asks === undefined ? undefined : JOBS[proof.asks]?.[language]
  return asks ? `${asks} · ${proof.job}` : proof.job
}

/** What the rows of a test show for the side and the order that the address asks for. */
export function useShown(score: Score, name: string, key = 'sort') {
  const { t, language } = useLanguage()
  const [params] = useSearchParams()
  const sideKey = key === 'sort' ? 'side' : `${key}-side`
  const table = `${key}-list`
  const { each, card, task, checkOfRows, beside = [] } = score
  const other = beside.find(({ arm }) => arm === params.get(sideKey))
  const proofs = other?.proofs ?? score.proofs
  const { rows } = other ?? card
  const sides = [
    { arm: undefined, label: name },
    ...beside.map((one) => ({ arm: one.arm, label: displayTool(one.name[language]) })),
  ].map((side) => Object.assign(side, { current: side.arm === other?.arm }))
  const columns: Columns = {
    main: card.model ? 'price' : 'read',
    lost: proofs.some((proof) => proof.lost !== undefined),
    kinds: proofs.some((proof) => proof.lost?.some(([kind]) => kind !== '')),
    check: proofs.some((proof) => proof.right !== undefined) ? checkOfRows : undefined,
    noun: task?.kept[language] ?? t('facts', 'fatos'),
    ...(each && task && { folders: capital(task.items[language]) }),
  }
  if (card.model) {
    const measured = (id: JobColumn): boolean =>
      proofs.some((proof) => proof.measures?.some((measure) => measure.id === id))
    const shown: JobColumn[] = ['price', 'right', score.time ?? 'wait', 'reasoned', 'requests']
    columns.job = {
      columns: shown.filter(
        (id) => id === 'price' || (id === 'right' ? columns.check !== undefined : measured(id)),
      ),
      facts: columns.check === 'facts',
      quiet: Boolean(score.unused) && !other,
    }
  }
  const heads: Column[] = [
    'name',
    ...(columns.job?.columns ?? (['without', 'with', 'change'] as const)),
    ...(columns.lost && !columns.job ? (['lost'] as const) : []),
  ]
  const first = firstSort(proofs, heads)
  const sort = sortOf(params.get(key), heads, first)
  const all = sorted(proofs, sort, (proof) => titleOf(proof, language))
  const folded = FOLDING.has(sort.by) ? all.filter(unchanged) : []
  return {
    key,
    table,
    sideKey,
    rows,
    columns,
    other,
    /** Every side, and apart from them the versions of the tool and the sides that are controls. */
    sides,
    versions: sides.filter(({ arm, current }) => arm === undefined || !CONTROLS.has(arm) || current),
    controls: sides.filter(({ arm }) => arm !== undefined && CONTROLS.has(arm)),
    name: other ? displayTool(other.name[language]) : name,
    sorting: { heads, sort, first },
    proofs: all,
    folded,
    changed: all.filter((proof) => !folded.includes(proof)),
    kind: task?.items[language] ?? t('examples', 'exemplos'),
  }
}

type Shown = ReturnType<typeof useShown>

/** Says that single jobs going both ways are chance, where no measure of the whole test is more than that. */
export function chanceWords(
  language: ReturnType<typeof useLanguage>['language'],
  { proofs, rows, columns: { job } }: Shown,
  early: boolean,
): string | undefined {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const spread = spreadOf(proofs)
  const price = rows.find(({ id }) => id === 'price')
  if (!job || !spread || !price || !isFilled(price) || price.unasked) return undefined
  const settled = job.columns.some((column) => {
    const row = rows.find(({ id }) => id === (column === 'right' && job.facts ? 'factsAnswer' : column))
    return row && isFilled(row) && row.proven && row.mark !== 'same'
  })
  if (settled) return undefined
  const all = averageOf(language, 'price', rows)?.difference
  const [least, most] = spread.map((size) => int(language, size))
  const sizes = least === most ? `${least}%` : t(`${least} to ${most}%`, `${least} a ${most}%`)
  return t(
    `Some jobs cost more and some less, by ${sizes}: ${early ? 'so far that may be chance' : 'that is chance'}. All together: ${all}.`,
    `Umas tarefas custam mais e outras menos, com diferenças de ${sizes}: ${early ? 'por ora pode ser acaso' : 'é acaso'}. No total: ${all}.`,
  )
}

const goneIn = ({ lost }: Proof): [gone: number, wanted: number] =>
  (lost ?? []).reduce<[number, number]>(([gone, wanted], [, one, of]) => [gone + one, wanted + of], [0, 0])

/** What one example of a single step lost, kind by kind, and its two lengths; for the row that is open. */
function Piece({ proof, columns }: { proof: Proof; columns: Columns }) {
  const { t, language } = useLanguage()
  const [without, own] = proof.value.map((value) => valueOf(language, columns.main, { value }))
  const lost = (proof.lost ?? []).map(([kind, gone, wanted]) => {
    const [count, all] = [int(language, gone), int(language, wanted)]
    const name = KINDS[kind]?.[language][wanted === 1 ? 0 : 1] ?? columns.noun
    return t(`${count} of ${all} ${name}`, `${count} de ${all} ${name}`)
  })
  return (
    <p className="s-piece">
      {t(`Tokens to read: ${without} without, ${own} with.`, `Tokens para ler: ${without} sem, ${own} com.`)}{' '}
      {proof.lost &&
        (lost.length > 0
          ? t(`Lost: ${lost.join(', ')}.`, `Perdido: ${lost.join(', ')}.`)
          : t('Nothing lost.', 'Nada perdido.'))}
    </p>
  )
}

function Line({
  proof,
  columns,
  name,
  most,
}: {
  proof: Example
  columns: Columns
  name: string
  most: number
}) {
  const { t, language } = useLanguage()
  const { pathname } = useLocation()
  const { pair, load, listen } = usePair(proof)
  const written = proof.value.map((value) => valueOf(language, columns.main, { value }))
  const tone = toneOfProof(proof)
  const [gone, wanted] = goneIn(proof)
  return (
    <li
      data-row={proof.id}
      style={glide(`${pathname}-${proof.href ?? proof.id}`)}
      ref={listen}
      onPointerEnter={load}
      onFocus={load}
    >
      <Fold
        title={
          <span className="jb-line" data-code={proof.code ? true : undefined}>
            <b className="jb-what">
              {proof.code ? <CommandLine of={proof.code} /> : titleOf(proof, language)}
            </b>
            <Bars values={proof.value} most={most} written={[written[0]!, written[1]!]} />
            <span className="jb-verdict">
              <State is={tone}>
                {isSlight(proof.change)
                  ? t('same', 'igual')
                  : `${percent(language, Math.abs(proof.change)).replace(/^\+/, '')} ${proof.change < 0 ? t('shorter', 'menor') : t('longer', 'maior')}`}
              </State>
              {gone > 0 && (
                <State is="bad">
                  {t(
                    `lost ${int(language, gone)} of ${int(language, wanted)}`,
                    `perdeu ${int(language, gone)} de ${int(language, wanted)}`,
                  )}
                </State>
              )}
            </span>
          </span>
        }
      >
        <Outputs
          proof={proof}
          pair={pair}
          name={name}
          kept={columns.noun}
          tone={tone}
          measured={<Piece proof={proof} columns={columns} />}
        />
      </Fold>
    </li>
  )
}

/** The examples of a test of single steps: a few rows of two bars each, and the others on demand. */
function Pieces({ shown }: { shown: Shown }) {
  const { t, language } = useLanguage()
  const { key, table, sideKey, versions, proofs, changed, folded, columns, name, sorting } = shown
  const asked = useAsked(table)
  const most = Math.max(0, ...proofs.flatMap((proof) => proof.value))
  const label = (head: Column): string => {
    if (head === 'name') return columns.folders ?? t('Command or file', 'Comando ou arquivo')
    if (head === 'without') return t('Without', 'Sem')
    if (head === 'with') return t('With', 'Com')
    if (head === 'change') return t('Difference', 'Diferença')
    return columns.kinds ? t('Lost', 'Perdido') : t(`Lost ${columns.noun}`, `Perda de ${columns.noun}`)
  }
  const list = (some: Example[]) => (
    <ul>
      {some.map((proof) => (
        <Line key={proof.id} proof={proof} columns={columns} name={name} most={most} />
      ))}
    </ul>
  )
  return (
    <section id={table} className="jb">
      {versions.length > 1 && (
        <Tabs
          label={t('Compared side', 'Lado comparado')}
          items={versions.map(({ arm, label: side, current }) => ({
            to: asked(sideKey, arm),
            label: side,
            current,
          }))}
        />
      )}
      <div className="jb-list k-card">
        <div className="jb-top">
          <Legend what={t('Tokens to read', 'Tokens para ler')} />
          <SortChoice sorting={{ ...sorting, label, key, table }} />
        </div>
        {list(changed.slice(0, FIRST))}
        {changed.length > FIRST && (
          <Fold
            title={t(
              `Show all ${int(language, changed.length)}`,
              `Mostrar as ${int(language, changed.length)}`,
            )}
          >
            {list(changed.slice(FIRST))}
          </Fold>
        )}
        {folded.length > 0 && <Fold title={unchangedWords(language, folded.length)}>{list(folded)}</Fold>}
      </div>
    </section>
  )
}

/** Every example of a test as a row, without and with the tool; each opens to both outputs. */
export function ProofList({ score, name, order }: { score: Score; name: string; order?: string }) {
  const shown = useShown(score, name, order)
  const { table, sideKey, rows, columns, versions, proofs, sorting } = shown
  if (!columns.job) return <Pieces shown={shown} />
  return (
    <Jobs
      id={table}
      order={shown.key}
      sideKey={sideKey}
      sides={versions.length > 1 ? versions : []}
      proofs={proofs}
      rows={rows}
      told={columns.job}
      sorting={sorting}
      name={shown.name}
      kept={columns.noun}
    />
  )
}
