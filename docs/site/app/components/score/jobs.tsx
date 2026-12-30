import { Link, useLocation } from 'react-router'
import { rises, sortWord, type Column, type Proof } from '../../../src/data/proofs.ts'
import { isFilled, type Row } from '../../../src/data/scorecard.ts'
import { int } from '../../../src/format.ts'
import { JOBS } from '../../../src/i18n/asked.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { CommandLine } from '../../figures/code.tsx'
import { Fold } from '../../figures/fold.tsx'
import { glide } from '../../figures/motion.tsx'
import { State, type Tone } from '../../figures/state.tsx'
import { Tabs } from '../../figures/tabs.tsx'
import { Phosphor, type Drawing } from '../../figures/drawing.tsx'
import { Count } from '../../kit/swap.tsx'
import { STATES } from '../five/words.ts'
import { Roll } from '../roll.tsx'
import { useLanguage } from '../use-language.ts'
import type { Example } from './data.server.ts'
import { useAsked, type Sorting } from './heads.tsx'
import { averageOf, jobOf, type JobColumn, type Said, type Told } from './job-cells.tsx'
import { Outputs, usePair } from './opened.tsx'
import { NAMES, openingLines, valueOf, MAY_BE_CHANCE, rangeOf } from './words.ts'
import './jobs.css'

/** So many jobs are on screen at once; the others open on demand. */
export const FIRST = 5

type Two = Record<LanguageId, string>

const two = (en: string, pt: string): Two => ({ en, 'pt-br': pt })

const TIME = { name: two('Wait', 'Espera'), icon: 'clock' as Drawing }

type Sizes = { lower: Two; higher: Two }

const sizes = (lower: Two, higher: Two): Sizes => ({ lower, higher })

/** A count of one takes the singular; Portuguese says it of every count under two. */
export const isOne = (language: LanguageId, size: string): boolean =>
  language === 'en' ? size === '1' : /^[01](,\d+)?$/.test(size)

const MEASURES: Record<JobColumn, Sizes & { name: Two; icon: Drawing; one?: Sizes }> = {
  price: {
    name: two('Price', 'Preço'),
    icon: 'currency-circle-dollar',
    lower: two('cheaper', 'mais barato'),
    higher: two('more expensive', 'mais caro'),
  },
  right: {
    name: two('Right answers', 'Respostas certas'),
    icon: 'check-circle',
    lower: two('fewer right', 'certas a menos'),
    higher: two('more right', 'certas a mais'),
    one: sizes(two('fewer right', 'certa a menos'), two('more right', 'certa a mais')),
  },
  wait: { ...TIME, lower: two('faster', 'mais rápido'), higher: two('slower', 'mais lento') },
  total: {
    ...TIME,
    name: two('Total time', 'Tempo total'),
    lower: two('faster', 'mais rápido'),
    higher: two('slower', 'mais lento'),
  },
  reasoned: {
    name: two('Reasoning', 'Raciocínio'),
    icon: 'brain',
    lower: two('less reasoning', 'menos raciocínio'),
    higher: two('more reasoning', 'mais raciocínio'),
  },
  requests: {
    name: two('Requests', 'Pedidos'),
    icon: 'arrows-clockwise',
    lower: two('fewer requests', 'pedidos a menos'),
    higher: two('more requests', 'pedidos a mais'),
    one: sizes(two('fewer request', 'pedido a menos'), two('more request', 'pedido a mais')),
  },
}

const FACTS = {
  name: two('Facts', 'Fatos'),
  lower: two('fewer facts', 'fatos a menos'),
  higher: two('more facts', 'fatos a mais'),
  one: sizes(two('fewer fact', 'fato a menos'), two('more fact', 'fato a mais')),
}

const measureOf = (column: JobColumn, facts: boolean) =>
  column === 'right' && facts ? { ...MEASURES.right, ...FACTS } : MEASURES[column]

const COUNTS = sizes(two('fewer', 'a menos'), two('more', 'a mais'))

const SIZES = sizes(two('less', 'menos'), two('more', 'mais'))

const COUNTED = new Set<JobColumn>(['right', 'requests'])

/** A difference in words: what it is more or less of. A share under one per cent is no difference. */
export function changeSaid(
  language: LanguageId,
  column: JobColumn,
  difference: string,
  facts = false,
  /** Set where the name of the measure stands right above, so that it is not said again. */
  short = false,
): string {
  const [, sign, size = ''] = /^([+-])(.+)$/.exec(difference) ?? []
  if (!sign || (size.endsWith('%') && Number.parseFloat(size.replace(',', '.')) < 1))
    return language === 'en' ? 'same' : 'igual'
  if (short) {
    const { lower, higher } = COUNTED.has(column) ? COUNTS : SIZES
    return `${size} ${(sign === '-' ? lower : higher)[language]}`
  }
  const measure = measureOf(column, facts)
  const { lower, higher } = (isOne(language, size) && measure.one) || measure
  return `${size} ${(sign === '-' ? lower : higher)[language]}`
}

const TITLES: Record<string, (job: string) => Two> = {
  fix: (job) => two(`Fix a bug in ${job}`, `Corrigir um erro no ${job}`),
  build: (job) => two(`Add a feature to ${job}`, `Criar um recurso no ${job}`),
  understand: (job) => two(`Answer a question about ${job}`, `Responder uma pergunta sobre o ${job}`),
}

type Sided = [without: number, own: number]

const valuesOf = (proof: Proof, column: JobColumn): Sided | undefined => {
  if (column === 'price') return proof.value
  if (column === 'right') return proof.right && [proof.right[0].passed, proof.right[1].passed]
  return proof.measures?.find(({ id }) => id === column)?.value
}

const written = (language: LanguageId, column: JobColumn, value: number): string =>
  valueOf(language, column, { value })

/** Grey for a tool that was never used, else green or red where the measure says so and yellow where not. */
const toneFor = (told: Told, tone: Tone | undefined): Tone => {
  if (told.quiet) return 'none'
  return tone === 'good' || tone === 'bad' ? tone : 'even'
}

const fewerIn = ({ right }: Proof): number => (right ? Math.max(0, right[0].passed - right[1].passed) : 0)

type Bared = {
  values: Sided
  /** The largest value of the list, which both bars are drawn against. */
  most: number
  /** Set where a value counts sessions; each one is then a bead in its own hole. */
  totals?: Sided
  written: [without: string, own: string]
}

const CLAY = ['block', 'pigment'] as const

/** The two sides of one row as two rolls on the scale of the list. Their numbers are for a screen reader. */
export function Bars({ values, most, totals, written: said }: Bared) {
  const { t } = useLanguage()
  return (
    <span className="jb-bars">
      {values.map((value, index) => (
        <span key={index}>
          <span className="p-hidden">
            {index === 0 ? t('without', 'sem') : t('with', 'com')} {said[index]}
          </span>
          {totals === undefined ? (
            <Roll share={most ? value / most : 0} clay={CLAY[index]} />
          ) : (
            <span className="jb-marks" aria-hidden="true">
              {Array.from({ length: totals[index]! }, (_, at) => (
                <span key={at}>{at < value && <i className="k-bead" data-tone={CLAY[index]} />}</span>
              ))}
            </span>
          )}
        </span>
      ))}
    </span>
  )
}

function Pair({ proof, column, most }: { proof: Proof; column: JobColumn; most: number }) {
  const { t, language } = useLanguage()
  const values = valuesOf(proof, column)
  if (!values) return <span className="jb-bars">{t('not measured', 'não medido')}</span>
  const totals: Sided | undefined =
    column === 'right' ? [proof.right![0].total, proof.right![1].total] : undefined
  const said = (index: 0 | 1): string =>
    totals === undefined
      ? written(language, column, values[index])
      : `${int(language, values[index])} ${t('of', 'de')} ${int(language, totals[index])}`
  return <Bars values={values} most={most} totals={totals} written={[said(0), said(1)]} />
}

/** Every measure of one job, without and with, for the row that is open. */
function Measured({ proof, told, name }: { proof: Proof; told: Told; name: string }) {
  const { t, language } = useLanguage()
  const rest =
    proof.measures?.filter(({ id }) => id !== 'total' && !told.columns.some((column) => column === id)) ?? []
  return (
    <table className="s-job">
      <thead>
        <tr>
          <td />
          <th scope="col">{t('Without', 'Sem')}</th>
          <th scope="col">{name}</th>
          <th scope="col">{t('Change', 'Diferença')}</th>
        </tr>
      </thead>
      <tbody>
        {told.columns.map((column) => {
          const said = jobOf(language, column, proof)
          const values = valuesOf(proof, column)
          if (!said || !values) return null
          const [without, own] =
            column === 'right'
              ? [said.without, said.own]
              : values.map((value) => written(language, column, value))
          return (
            <tr key={column}>
              <th scope="row">{measureOf(column, told.facts).name[language]}</th>
              <td>{without}</td>
              <td>{own}</td>
              <td>
                <State is={toneFor(told, said.tone)}>
                  {changeSaid(language, column, said.difference, told.facts)}
                </State>
              </td>
            </tr>
          )
        })}
        {rest.map(({ id, value: [without, own] }) => (
          <tr key={id}>
            <th scope="row">{NAMES[id][language]}</th>
            <td>{valueOf(language, id, { value: without })}</td>
            <td>{valueOf(language, id, { value: own })}</td>
            <td />
          </tr>
        ))}
      </tbody>
    </table>
  )
}

/** Libraries whose own name is not written in small letters. */
const LIBRARIES: Record<string, string> = {
  bigcache: 'BigCache',
  goldmark: 'Goldmark',
  nodemailer: 'Nodemailer',
  suncalc: 'SunCalc',
}

/** The name of a row, short enough to stand on one line: what it ran on, and in grey what was asked of it. */
function Named({ proof }: { proof: Example }) {
  const { language } = useLanguage()
  if (proof.code) return <CommandLine of={proof.code} />
  const kind = proof.asks === undefined ? undefined : JOBS[proof.asks]?.[language]
  if (!kind) return proof.job
  return (
    <>
      {LIBRARIES[proof.job] ?? proof.job} <span className="jb-kind">· {kind.toLowerCase()}</span>
    </>
  )
}

type Shown = {
  column: JobColumn
  told: Told
  most: number
  name: string
  kept: string
}

/** One job: what it is, the two sides of the chosen measure and the difference; a click opens everything else. */
function Job({ proof, column, told, most, name, kept }: Shown & { proof: Example }) {
  const { t, language } = useLanguage()
  const { pathname } = useLocation()
  const { pair, load, listen } = usePair(proof)
  const said = jobOf(language, column, proof)
  const tone = toneFor(told, said?.tone)
  const fewer = fewerIn(proof)
  const titled = proof.asks === undefined ? undefined : TITLES[proof.asks]?.(proof.job)[language]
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
          <span className="jb-line">
            <b className="jb-what" title={titled}>
              <Named proof={proof} />
            </b>
            <Pair proof={proof} column={column} most={most} />
            <span className="jb-verdict">
              {said && <State is={tone}>{changeSaid(language, column, said.difference, told.facts)}</State>}
              {fewer > 0 && column !== 'right' && (
                <State is="bad">
                  {changeSaid(language, 'right', `-${int(language, fewer)}`, told.facts)}
                </State>
              )}
              {!said && <span>{t('not measured', 'não medido')}</span>}
            </span>
          </span>
        }
      >
        {titled && <p className="jb-full">{titled}</p>}
        <Outputs
          proof={proof}
          pair={pair}
          name={name}
          kept={kept}
          tone={toneFor(told, jobOf(language, 'price', proof)?.tone)}
          measured={<Measured proof={proof} told={told} name={name} />}
        />
      </Fold>
    </li>
  )
}

/** The numbers of a tile: without, an arrow, and with, which drops the unit of money said once. */
function numbersOf(
  language: LanguageId,
  column: JobColumn,
  rows: Row[],
  said: Said,
): [without: string, own: string] {
  if (column === 'right') return [said.without.split(' ')[0]!, said.own.split(' ')[0]!]
  const price = column === 'price' ? rows.find(({ id }) => id === 'price') : undefined
  if (!price || !isFilled(price)) return [said.without, said.own]
  const [without, own] = price.sides.map((side) => written(language, column, side.value))
  return [without!, own!.replace(/^(US)?\$ ?/, '')]
}

/** What a reader of the tiles has to know beside their numbers: which prove nothing, and which lack jobs. */
export function tileNotes(language: LanguageId, rows: Row[], proofs: Proof[], told: Told): string[] {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const found = told.columns.flatMap((column) => {
    const said = averageOf(language, column, rows, told.facts)
    return said ? [{ column, said, name: measureOf(column, told.facts).name[language] }] : []
  })
  const open = found.flatMap(({ name, said: { opening, without, own } }) =>
    opening && !told.quiet && without !== own ? [{ name: lowerFirst(name), opening }] : [],
  )
  const partly = found.flatMap(({ column, name }) => {
    const timed = proofs.filter((proof) => valuesOf(proof, column)).length
    return timed > 0 && timed < proofs.length && column !== 'right'
      ? [
          t(
            `${name}: measured in ${int(language, timed)} of ${int(language, proofs.length)} jobs.`,
            `${name}: medido em ${int(language, timed)} das ${int(language, proofs.length)} tarefas.`,
          ),
        ]
      : []
  })
  return [...openingLines(language, open), ...partly]
}

const lowerFirst = (text: string): string => text.charAt(0).toLowerCase() + text.slice(1)

/** Why the number of a tile is yellow, for the place right under it. */
function whyEven(language: LanguageId, row: Row | undefined): string | undefined {
  if (!row || !isFilled(row) || row.id === 'right' || row.sides[0].value === row.sides[1].value)
    return undefined
  if (row.doubt) return STATES.doubt[language]
  return row.proven ? STATES.slight[language] : (rangeOf(language, row) ?? MAY_BE_CHANCE[language])
}

/** All jobs together, one tile for each measure; a click on a tile shows that measure in the list. */
function Tiles({
  rows,
  told,
  chosen,
  to,
}: {
  rows: Row[]
  told: Told
  chosen: JobColumn
  to: (column: JobColumn) => ReturnType<ReturnType<typeof useAsked>>
}) {
  const { t, language } = useLanguage()
  return (
    <ul className="jb-tiles">
      {told.columns.map((column) => {
        const said = averageOf(language, column, rows, told.facts)
        if (!said) return null
        const [without, own] = numbersOf(language, column, rows, said)
        const measure = measureOf(column, told.facts)
        const row = rows.find(({ id }) => id === column)
        const why = toneFor(told, said.tone) === 'even' ? whyEven(language, row) : undefined
        return (
          <li key={column}>
            <Link
              className="k-card"
              to={to(column)}
              aria-current={column === chosen ? 'true' : undefined}
              preventScrollReset
              replace
              viewTransition
            >
              <span className="jb-name">
                <Phosphor name={measure.icon} />
                {measure.name[language]}
              </span>
              <State is={toneFor(told, said.tone)}>
                {changeSaid(language, column, said.difference, told.facts, true)}
              </State>
              {why && <small>{why}</small>}
              <span className="jb-values">
                <span className="p-hidden">{t('without', 'sem')} </span>
                <Count>{without}</Count> <span aria-hidden="true">→</span>{' '}
                <span className="p-hidden">{t('with', 'com')} </span>
                <Count>{own}</Count>
              </span>
            </Link>
          </li>
        )
      })}
    </ul>
  )
}

export type Side = { arm: string | undefined; label: string; current: boolean }

/** What the bars of a list stand for, said once above them. */
export function Legend({ what }: { what?: string }) {
  const { t } = useLanguage()
  return (
    <span className="jb-key">
      {what && <span>{what}:</span>}
      {[t('without', 'sem'), t('with', 'com')].map((side, index) => (
        <span key={side}>
          <i className="k-bead" data-tone={CLAY[index]} aria-hidden="true" />
          {side}
        </span>
      ))}
    </span>
  )
}

/**
 * The jobs of a test as a picture: the average of each measure, which also chooses the one of the list, and a row
 * for each job with its two sides on one scale. Everything else of a job is one click away.
 */
export function Jobs({
  id,
  order,
  sideKey,
  sides,
  proofs,
  rows,
  told,
  sorting,
  name,
  kept,
}: {
  id: string
  /** The word of the address that holds the measure and its order. */
  order: string
  sideKey: string
  /** The versions of the tool to choose from; none where the tool stands in one way only. */
  sides: Side[]
  /** In the order that the address asks for. */
  proofs: Example[]
  rows: Row[]
  told: Told
  sorting: Pick<Sorting, 'sort' | 'first'>
  name: string
  kept: string
}) {
  const { t, language } = useLanguage()
  const asked = useAsked(id)
  const { sort, first } = sorting
  const column = told.columns.find((one) => one === sort.by) ?? 'price'
  const at = (by: Column, back: boolean) =>
    asked(order, by === first.by && back === first.back ? undefined : sortWord({ by, back }))
  const most = Math.max(0, ...proofs.flatMap((proof) => valuesOf(proof, column) ?? []))
  const shown: Shown = { column, told, most, name, kept }
  const list = (some: Example[]) => (
    <ul>
      {some.map((proof) => (
        <Job key={proof.id} proof={proof} {...shown} />
      ))}
    </ul>
  )
  const rest = proofs.slice(FIRST)
  const losses = sort.back !== (column === 'right' && rises(sort))
  const turned = losses
    ? t('Biggest loss first', 'Maior perda primeiro')
    : t('Biggest gain first', 'Maior ganho primeiro')
  return (
    <section id={id} className="jb">
      {sides.length > 0 && (
        <Tabs
          label={order === 'sort' ? t('Compared side', 'Lado comparado') : t('Second side', 'Segundo lado')}
          items={sides.map(({ arm, label, current }) => ({ to: asked(sideKey, arm), label, current }))}
        />
      )}
      <Tiles rows={rows} told={told} chosen={column} to={(by) => at(by, false)} />
      <div className="jb-list k-card">
        <div className="jb-top">
          <Legend />
          <Link
            className="k-round"
            data-size="small"
            to={at(column, !sort.back)}
            title={turned}
            aria-label={turned}
            preventScrollReset
            replace
            viewTransition
          >
            <Phosphor name="swap" />
          </Link>
        </div>
        {list(proofs.slice(0, FIRST))}
        {rest.length > 0 && (
          <Fold
            title={t(
              `Show all ${int(language, proofs.length)}`,
              `Mostrar as ${int(language, proofs.length)}`,
            )}
          >
            {list(rest)}
          </Fold>
        )}
      </div>
    </section>
  )
}
