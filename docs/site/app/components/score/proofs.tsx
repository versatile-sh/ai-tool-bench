import { useState, type ReactNode } from 'react'
import { Link, useLocation, useSearchParams } from 'react-router'
import { unchangedWords, unnumberedWords, untimedWords } from '../../../src/data/counted.ts'
import { isSlight } from '../../../src/data/duel.ts'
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
import { isFilled, type MeasureId, type Row } from '../../../src/data/scorecard.ts'
import { JOBS, KINDS } from '../../../src/i18n/asked.ts'
import { CommandLine, easeHeight, Fold, glide, State, type Tone } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import type { LensExample } from '../lens/data.server.ts'
import { Lens } from '../lens/lens.tsx'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { Example, Sample, Score } from './data.server.ts'
import { Average } from './average.tsx'
import { ColumnHead, SortChoice, useAsked, type Sorting } from './heads.tsx'
import { averageOf, JobCells, nameOf, widthOf, type JobColumn, type Told } from './job-cells.tsx'
import { SamplePair } from './sample.tsx'
import { NAMES, valueOf } from './words.ts'

/** So many changed examples are on screen at once, on a wide page and on a phone; the others open on demand. */
const FIRST = { wide: 8, narrow: 5 }

/** The heads under which examples that came out the same are folded away; under another one they would hide. */
const FOLDING = new Set<Column>(['price', 'change', 'lost'])

type Both = Sample & { lens?: LensExample }

type Opened = Both | 'loading' | 'failed'

const isSample = (value: unknown): value is Both =>
  typeof value === 'object' && value !== null && 'without' in value && 'with' in value

/** Less is good and more is bad; a difference under one per cent is neither, and less with a loss is a catch. */
export const toneOfChange = ({ change, lost = [] }: Pick<Proof, 'change' | 'lost'>): Tone | undefined =>
  isSlight(change) ? undefined : change > 0 ? 'bad' : lost.length > 0 ? 'mid' : 'good'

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

function Lost({ proof, columns }: { proof: Proof; columns: Columns }) {
  const { t, language } = useLanguage()
  if (!columns.lost) return null
  const said = (proof.lost ?? []).map(([kind, gone, wanted]) => {
    const [count, all] = [int(language, gone), int(language, wanted)]
    const name = KINDS[kind]?.[language][wanted === 1 ? 0 : 1]
    const amount = t(`${count} of ${all}`, `${count} de ${all}`)
    return [kind, name ? `${amount} ${name}` : amount] as const
  })
  return (
    <span data-cell="lost">
      {proof.lost &&
        (said.length > 0 ? (
          <State is="bad">
            <i>{t('lost ', 'perdeu ')}</i>
            {said.map(([kind, amount], index) => (
              <span key={kind} className="s-kind">
                {index < said.length - 1 ? `${amount},` : amount}
              </span>
            ))}
          </State>
        ) : (
          <State is="good">
            {t('nothing', 'nada')}
            <i>{t(' lost', ' perdido')}</i>
          </State>
        ))}
    </span>
  )
}

const IN_ROW = new Set<MeasureId>(['reasoned', 'requests'])

/** How the job was asked, in the words of a person, and the measures that its row has no column for. */
function Job({ proof, name }: { proof: Proof; name: string }) {
  const { t, language } = useLanguage()
  const more = proof.measures?.filter(({ id }) => !IN_ROW.has(id)) ?? []
  return (
    <>
      {proof.untimed && <p className="s-untimed">{untimedWords(language, proof.untimed)}</p>}
      {proof.asked && (
        <figure className="s-chat">
          <figcaption>
            {proof.asked.all.length > 1
              ? t(
                  `As a person asked it, in ${int(language, proof.asked.all.length)} ways`,
                  `Como uma pessoa pediu, de ${int(language, proof.asked.all.length)} jeitos`,
                )
              : t('As a person asked it', 'Como uma pessoa pediu')}
          </figcaption>
          {proof.asked.all.map((text) => (
            <blockquote key={text} lang="en">
              {text}
            </blockquote>
          ))}
        </figure>
      )}
      {more.length > 0 && (
        <table className="s-job">
          <thead>
            <tr>
              <td />
              <th scope="col">{t('Without', 'Sem')}</th>
              <th scope="col">{name}</th>
            </tr>
          </thead>
          <tbody>
            {more.map(({ id, value: [without, own] }) => (
              <tr key={id}>
                <th scope="row">{NAMES[id][language]}</th>
                <td>{valueOf(language, id, { value: without })}</td>
                <td>{valueOf(language, id, { value: own })}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}

function Outputs({ proof, pair, name, kept }: { proof: Proof; pair?: Opened; name: string; kept: string }) {
  const { t, language, path } = useLanguage()
  const hidden = typeof pair === 'object' && Boolean(pair.without.withheld ?? pair.with.withheld)
  return (
    <div className="s-opened" ref={easeHeight}>
      <Job proof={proof} name={name} />
      {pair === 'loading' && <p className="s-wait">{t('Reading both outputs…', 'Lendo as duas saídas…')}</p>}
      {pair === 'failed' && (
        <p className="s-wait">{t('They could not be read here.', 'Não deu para ler aqui.')}</p>
      )}
      {typeof pair === 'object' && pair.lens && <Lens example={pair.lens} />}
      {typeof pair === 'object' && !pair.lens && (
        <>
          {pair.without.command && (
            <dl className="s-commands">
              <div>
                <dt>{t('Without', 'Sem')}</dt>
                <dd>
                  <CommandLine of={pair.without.command} />
                </dd>
              </div>
              <div>
                <dt>{name}</dt>
                <dd>{pair.with.command && <CommandLine of={pair.with.command} />}</dd>
              </div>
            </dl>
          )}
          <SamplePair
            sample={pair}
            name={name}
            kept={kept}
            delta={{ said: percent(language, proof.change), tone: toneOfChange(proof) }}
          />
        </>
      )}
      {proof.href && !(typeof pair === 'object' && pair.lens) && (
        <Link className="s-whole" to={path(proof.href)}>
          {hidden
            ? t('The exact record', 'O registro exato')
            : t('Both whole outputs', 'As duas saídas inteiras')}
        </Link>
      )}
    </div>
  )
}

function titleOf(proof: Proof, language: ReturnType<typeof useLanguage>['language']): string {
  const asks = proof.asks === undefined ? undefined : JOBS[proof.asks]?.[language]
  return asks ? `${asks} · ${proof.job}` : proof.job
}

function Line({
  proof,
  columns,
  name,
  only,
}: {
  proof: Example
  columns: Columns
  name: string
  only?: 'wide' | 'narrow'
}) {
  const { t, language } = useLanguage()
  const { pathname } = useLocation()
  const [pair, setPair] = useState<Opened>()
  const load = (): void => {
    if (!proof.pair || (pair && pair !== 'failed')) return
    setPair('loading')
    void fetch(proof.pair)
      .then((response) => response.json())
      .then((body: unknown) => setPair(isSample(body) ? body : 'failed'))
      .catch(() => setPair('failed'))
  }
  const opened = ({ target }: Event): void => {
    if (target instanceof HTMLDetailsElement && target.open) load()
  }
  const listen = (node: HTMLLIElement | null): (() => void) | undefined => {
    node?.addEventListener('toggle', opened, true)
    return node ? () => node.removeEventListener('toggle', opened, true) : undefined
  }
  const [without, own] = proof.value.map((value) => valueOf(language, columns.main, { value }))
  const title = titleOf(proof, language)
  const tone = toneOfChange(proof)
  const named = proof.code ? <CommandLine of={proof.code} /> : title
  return (
    <li
      data-row={proof.id}
      data-only={only}
      style={glide(`${pathname}-${proof.href ?? proof.id}`)}
      ref={listen}
      onPointerEnter={load}
      onFocus={load}
    >
      <Fold
        title={
          proof.asked ? (
            <span className="s-titled">
              <span>{named}</span>
              <q lang="en">{proof.asked.short}</q>
            </span>
          ) : (
            named
          )
        }
        side={
          columns.job ? (
            <JobCells proof={proof} told={columns.job} />
          ) : (
            <>
              <span data-cell="without">
                <i>{t('without ', 'sem ')}</i>
                {without}
              </span>
              <span data-cell="with">
                <i>{t('with ', 'com ')}</i>
                {own}
              </span>
              <b data-cell="change" data-tone={tone}>
                {percent(language, proof.change)}
              </b>
              <Lost proof={proof} columns={columns} />
            </>
          )
        }
      >
        <Outputs proof={proof} pair={pair} name={name} kept={columns.noun} />
      </Fold>
    </li>
  )
}

type Listed = {
  proofs: Example[]
  columns: Columns
  name: string
  /** The rows past what a phone shows at once belong to one of the two widths. */
  only?: 'wide' | 'narrow'
}

const PAST = FIRST.wide - FIRST.narrow

function Rows({ proofs, columns, name, only }: Listed) {
  const shared = (at: number): 'wide' | 'narrow' | undefined => {
    if (only === 'wide') return at < FIRST.narrow ? undefined : 'wide'
    return only === 'narrow' && at < PAST ? 'narrow' : undefined
  }
  return (
    <ul>
      {proofs.map((proof, at) => (
        <Line key={proof.id} proof={proof} columns={columns} name={name} only={shared(at)} />
      ))}
    </ul>
  )
}

function More({ label, ...rows }: Listed & { label: ReactNode }) {
  if (rows.proofs.length === 0) return null
  const fold = (
    <Fold title={label}>
      <Rows {...rows} />
    </Fold>
  )
  return rows.only === 'narrow' && rows.proofs.length <= PAST ? <div data-only="narrow">{fold}</div> : fold
}

/** How many rows are still closed, which is more on a phone. */
function Rest({ of }: { of: number }) {
  const { t, language } = useLanguage()
  return (
    <>
      {(['wide', 'narrow'] as const).map((width) => {
        const rest = int(language, of - FIRST[width])
        return (
          <span key={width} data-only={width}>
            {t(`${rest} more`, `Mais ${rest}`)}
          </span>
        )
      })}
    </>
  )
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** What the parts of a row say, where a narrow page has no names above the columns. */
function Key({ columns }: { columns: Columns }) {
  const { t } = useLanguage()
  const price = columns.main === 'price'
  return (
    <p className="s-proof-key">
      {price
        ? t(
            'Each job: every measure without and with, and the difference.',
            'Cada tarefa: cada medida sem e com, e a diferença.',
          )
        : !columns.lost
          ? t(
              'Each row: tokens without and with, and the difference.',
              'Cada linha: tokens sem e com, e a diferença.',
            )
          : columns.kinds
            ? t(
                'Each row: tokens without and with, the difference, and what was lost.',
                'Cada linha: tokens sem e com, a diferença e o que se perdeu.',
              )
            : t(
                `Each row: tokens without and with, the difference, and the lost ${columns.noun}.`,
                `Cada linha: tokens sem e com, a diferença e a perda de ${columns.noun}.`,
              )}
    </p>
  )
}

function Head({ columns, sorting }: { columns: Columns; sorting: Sorting }) {
  const { t } = useLanguage()
  return (
    <div
      className="s-proof-head"
      data-unwritten
      role="table"
      aria-label={t('Sort the rows', 'Ordenar as linhas')}
    >
      <div role="row">
        <ColumnHead head="name" sorting={sorting} after>
          {columns.job && <small>{t('without → with', 'sem → com')}</small>}
        </ColumnHead>
        <span className="s-numbers">
          {!columns.job && <b aria-hidden="true">{t('Tokens to read', 'Tokens para ler')}</b>}
          {sorting.heads.slice(1).map((head) => (
            <ColumnHead key={head} head={head} sorting={sorting} after={head === 'lost'} />
          ))}
        </span>
      </div>
    </div>
  )
}

/** Says that single jobs going both ways are chance, where no measure of the whole test is more than that. */
function Chance({ proofs, rows, job, early }: { proofs: Proof[]; rows: Row[]; job: Told; early: boolean }) {
  const { t, language } = useLanguage()
  const spread = spreadOf(proofs)
  const price = rows.find(({ id }) => id === 'price')
  const settled = job.columns.some((column) => {
    const row = rows.find(({ id }) => id === (column === 'right' && job.facts ? 'factsAnswer' : column))
    return row && isFilled(row) && row.proven && row.mark !== 'same'
  })
  if (!spread || !price || !isFilled(price) || price.unasked || settled) return null
  const all = averageOf(language, 'price', rows)?.difference
  const [least, most] = spread.map((size) => int(language, size))
  const sizes = least === most ? `${least}%` : t(`${least} to ${most}%`, `${least} a ${most}%`)
  return (
    <p className="s-chance">
      {t(
        `Some jobs cost more and some less, by ${sizes}: ${early ? 'so far that may be chance' : 'that is chance'}. All together: ${all}.`,
        `Umas tarefas custam mais e outras menos, com diferenças de ${sizes}: ${early ? 'por ora pode ser acaso' : 'é acaso'}. No total: ${all}.`,
      )}
    </p>
  )
}

/** Every example of a test as a row, without and with the tool; each opens to both outputs. */
export function ProofList({
  score,
  name,
  order: key = 'sort',
}: {
  score: Score
  name: string
  order?: string
}) {
  const { t, language } = useLanguage()
  const [params] = useSearchParams()
  const sideKey = key === 'sort' ? 'side' : `${key}-side`
  const table = `${key}-list`
  const asked = useAsked(table)
  const { each, card, task, items, checkOfRows, beside = [] } = score
  const other = beside.find(({ arm }) => arm === params.get(sideKey))
  const proofs = other?.proofs ?? score.proofs
  const shownName = other ? displayTool(other.name[language]) : name
  const { rows } = other ?? card
  const sides = [
    { arm: undefined, label: name },
    ...beside.map((one) => ({ arm: one.arm, label: displayTool(one.name[language]) })),
  ]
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
    const shown: JobColumn[] = ['price', 'right', score.time ?? 'total', 'reasoned', 'requests']
    columns.job = {
      columns: shown.filter(
        (id) => id === 'price' || (id === 'right' ? columns.check !== undefined : measured(id)),
      ),
      facts: columns.check === 'facts',
      quiet: Boolean(score.unused) && !other,
      doubt: rows.some((row) => isFilled(row) && row.doubt),
    }
  }
  const widths = columns.job
    ? columns.job.columns.map(widthOf)
    : ['5rem 5rem 5.5rem', columns.lost && (columns.kinds ? '17.5rem' : '14rem')]
  const heads: Column[] = [
    'name',
    ...(columns.job?.columns ?? (['without', 'with', 'change'] as const)),
    ...(columns.lost && !columns.job ? (['lost'] as const) : []),
  ]
  const label = (head: Column): string => {
    if (head === 'name')
      return columns.folders ?? (card.model ? t('Job', 'Tarefa') : t('Command or file', 'Comando ou arquivo'))
    if (head === 'without') return t('Without', 'Sem')
    if (head === 'with') return t('With', 'Com')
    if (head === 'change') return t('Difference', 'Diferença')
    if (head === 'lost')
      return columns.kinds ? t('Lost', 'Perdido') : t(`Lost ${columns.noun}`, `Perda de ${columns.noun}`)
    return t(...nameOf(head, columns.job?.facts ?? false))
  }
  const first = firstSort(proofs, heads)
  const sorting = { heads, sort: sortOf(params.get(key), heads, first), first, label, key, table }
  const all = sorted(proofs, sorting.sort, (proof) => titleOf(proof, language))
  const folded = FOLDING.has(sorting.sort.by) ? all.filter(unchanged) : []
  const changed = all.filter((proof) => !folded.includes(proof))
  const count = int(language, proofs.length)
  const kind = task?.items[language] ?? t('examples', 'exemplos')
  return (
    <section
      id={table}
      className="s-proofs"
      data-jobs={card.model || undefined}
      style={vars({ '--cols': widths.filter(Boolean).join(' ') })}
    >
      <header>
        <h3>
          {beside.length > 0
            ? `${count} ${kind}`
            : t(`${count} ${kind}, without and with ${name}`, `${count} ${kind}, sem e com ${name}`)}
        </h3>
        <div className="s-controls">
          {beside.length > 0 && (
            <nav data-choice aria-label={t('Compared side', 'Lado comparado')}>
              <span>{t('With', 'Com')}</span>
              {sides.map(({ arm, label: side }) => (
                <Link
                  key={arm ?? ''}
                  to={asked(sideKey, arm)}
                  aria-current={arm === other?.arm ? 'true' : undefined}
                  preventScrollReset
                  replace
                >
                  {side}
                </Link>
              ))}
            </nav>
          )}
          <SortChoice sorting={sorting} />
        </div>
      </header>
      {!card.model && (
        <p className="s-unmeasured">
          <State is="none">
            {t('Time and reasoning: no result yet', 'Tempo e raciocínio: sem resultado ainda')}
          </State>
          <span>{t('No AI ran in this test.', 'Nenhuma IA rodou neste teste.')}</span>
        </p>
      )}
      {each && (
        <p className="s-each">
          {t('The same command in every row:', 'O mesmo comando em cada linha:')} <CommandLine of={each} />
        </p>
      )}
      {columns.job && <Chance proofs={proofs} rows={rows} job={columns.job} early={Boolean(score.first)} />}
      <Head columns={columns} sorting={sorting} />
      <Average rows={rows} proofs={proofs} kind={kind} job={columns.job} lost={columns.lost} />
      <Key columns={columns} />
      <Rows proofs={changed.slice(0, FIRST.wide)} columns={columns} name={shownName} only="wide" />
      <More
        label={<Rest of={changed.length} />}
        proofs={changed.slice(FIRST.narrow)}
        columns={columns}
        name={shownName}
        only="narrow"
      />
      <More
        label={unchangedWords(language, folded.length)}
        proofs={folded}
        columns={columns}
        name={shownName}
      />
      {items > proofs.length && (
        <p className="s-unmeasured">{unnumberedWords(language, items - proofs.length)}</p>
      )}
    </section>
  )
}
