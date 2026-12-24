import type { ReactNode } from 'react'
import { Link, useLocation } from 'react-router'
import { rises, sortWord, type Column, type Proof } from '../../../src/data/proofs.ts'
import { isFilled, type Row } from '../../../src/data/scorecard.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { CommandLine, Fold, glide, State, Tabs, type Tone } from '../../kit/index.tsx'
import { Phosphor, type Drawing } from '../../kit/phosphor.tsx'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import type { Example } from './data.server.ts'
import { useAsked, type Sorting } from './heads.tsx'
import { averageOf, jobOf, type JobColumn, type Told } from './job-cells.tsx'
import { Outputs, usePair } from './opened.tsx'
import { NAMES, valueOf } from './words.ts'
import './jobs.css'

/** So many jobs are on screen at once; the others open on demand. */
const FIRST = 8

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

/** A difference in words: what it is more or less of. A share under one per cent is no difference. */
export function changeSaid(
  language: LanguageId,
  column: JobColumn,
  difference: string,
  facts = false,
): string {
  const [, sign, size = ''] = /^([+-])(.+)$/.exec(difference) ?? []
  if (!sign || (size.endsWith('%') && Number.parseFloat(size.replace(',', '.')) < 1))
    return language === 'en' ? 'same' : 'igual'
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

/** The two sides of one job on the scale of the whole list; right answers are one mark for each session. */
function Pair({ proof, column, most, tone }: { proof: Proof; column: JobColumn; most: number; tone: Tone }) {
  const { t, language } = useLanguage()
  const values = valuesOf(proof, column)
  if (!values) return <span className="jb-bars">{t('not measured', 'não medido')}</span>
  return (
    <span className="jb-bars" data-tone={tone}>
      {values.map((value, index) => {
        const of = column === 'right' ? proof.right![index]!.total : undefined
        return (
          <span key={index} data-side={index === 0 ? 'without' : 'with'}>
            <i>{index === 0 ? t('without', 'sem') : t('with', 'com')}</i>
            {of === undefined ? (
              <span className="jb-track" aria-hidden="true">
                <span style={vars({ '--share': `${most ? (100 * value) / most : 0}%` })} />
              </span>
            ) : (
              <span className="jb-marks" aria-hidden="true">
                {Array.from({ length: of }, (_, at) => (
                  <span key={at} data-full={at < value || undefined} />
                ))}
              </span>
            )}
            <em>
              {of === undefined
                ? written(language, column, value)
                : `${int(language, value)} ${t('of', 'de')} ${int(language, of)}`}
            </em>
          </span>
        )
      })}
    </span>
  )
}

/** Every measure of one job, without and with, for the row that is open. */
function Measured({ proof, told, name }: { proof: Proof; told: Told; name: string }) {
  const { t, language } = useLanguage()
  const rest = proof.measures?.filter(({ id }) => !told.columns.some((column) => column === id)) ?? []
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
            <span className="jb-what">
              <b>{proof.code ? <CommandLine of={proof.code} /> : (titled ?? proof.job)}</b>
              {proof.asked && <q lang="en">{proof.asked.short}</q>}
            </span>
            <Pair proof={proof} column={column} most={most} tone={tone} />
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

/** All jobs together, one tile for each measure; a click on a tile shows that measure in the list. */
function Tiles({
  rows,
  proofs,
  told,
  chosen,
  to,
}: {
  rows: Row[]
  proofs: Proof[]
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
        const price = column === 'price' ? rows.find(({ id }) => id === 'price') : undefined
        const [without, own] =
          price && isFilled(price)
            ? price.sides.map((side) => written(language, column, side.value))
            : [said.without, said.own]
        const timed = proofs.filter((proof) => valuesOf(proof, column)).length
        const measure = measureOf(column, told.facts)
        const open = !told.quiet && !said.tone && !said.sure && said.without !== said.own
        const notes = [
          open && t('may be chance', 'pode ser acaso'),
          timed > 0 &&
            timed < proofs.length &&
            column !== 'right' &&
            t(
              `from ${int(language, timed)} of ${int(language, proofs.length)} jobs`,
              `de ${int(language, timed)} das ${int(language, proofs.length)} tarefas`,
            ),
        ].filter(Boolean)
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
                {changeSaid(language, column, said.difference, told.facts)}
              </State>
              <span className="jb-values">
                <span>{t(`${without} without,`, `${without} sem,`)}</span>{' '}
                <span>{t(`${own} with`, `${own} com`)}</span>
              </span>
              {notes.length > 0 && <small>{notes.join(' · ')}</small>}
            </Link>
          </li>
        )
      })}
    </ul>
  )
}

export type Side = { arm: string | undefined; label: string; current: boolean }

/**
 * The jobs of a test as a picture: the average of each measure, a choice of one of them, and a row for each job
 * with its two sides on one scale. Everything else of a job is one click away.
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
  heading,
  chance,
  each,
  unnumbered,
}: {
  id: string
  /** The word of the address that holds the measure and its order. */
  order: string
  sideKey: string
  sides: Side[]
  /** In the order that the address asks for. */
  proofs: Example[]
  rows: Row[]
  told: Told
  sorting: Pick<Sorting, 'sort' | 'first'>
  name: string
  kept: string
  heading: string
  chance?: ReactNode
  /** The command that every row ran. */
  each?: ReactNode
  unnumbered?: string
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
  return (
    <section id={id} className="jb">
      <header>
        <h3>{heading}</h3>
        {sides.length > 0 && (
          <div className="jb-sides">
            <p>{t('Compared with nothing installed:', 'Comparado com nada instalado:')}</p>
            <Tabs
              label={
                order === 'sort' ? t('Compared side', 'Lado comparado') : t('Second side', 'Segundo lado')
              }
              items={sides.map(({ arm, label, current }) => ({ to: asked(sideKey, arm), label, current }))}
            />
          </div>
        )}
      </header>
      <Tiles rows={rows} proofs={proofs} told={told} chosen={column} to={(by) => at(by, false)} />
      <div className="jb-choice">
        <Tabs
          label={order === 'sort' ? t('Measure', 'Medida') : t('Second measure', 'Segunda medida')}
          items={told.columns.map((one) => ({
            to: at(one, false),
            label: measureOf(one, told.facts).name[language],
            current: one === column,
          }))}
        />
        <Link
          className="k-button jb-turn"
          to={at(column, !sort.back)}
          preventScrollReset
          replace
          viewTransition
        >
          <Phosphor name="swap" />
          {losses
            ? t('Biggest loss first', 'Maior perda primeiro')
            : t('Biggest gain first', 'Maior ganho primeiro')}
        </Link>
      </div>
      {chance}
      {!told.quiet && (
        <p className="jb-legend">
          {t(
            'The colour is about this one job; the tiles say what holds for all.',
            'A cor fala só desta tarefa; os quadros acima dizem o que vale para todas.',
          )}
        </p>
      )}
      {each && (
        <p className="s-each">
          {t('The same command in every row:', 'O mesmo comando em cada linha:')} {each}
        </p>
      )}
      <div className="jb-list k-card">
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
      {unnumbered && <p className="s-unmeasured">{unnumbered}</p>}
    </section>
  )
}
