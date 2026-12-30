import { useState } from 'react'
import { Link } from 'react-router'
import { amounts, duel, statDuels, type Duel, type Stat } from '../../src/data/duel.ts'
import type { Test } from '../../src/data/report.server.ts'
import { int, percent } from '../../src/format.ts'
import { Fold } from '../figures/fold.tsx'
import { Icon } from '../kit/icon.tsx'
import { measureName } from './comparison.tsx'
import { placesAcross } from './scales.ts'
import { NO_SIDE } from './score/words.ts'
import { SideTable, type Column } from './side-table.tsx'
import { useLanguage } from './use-language.ts'
import { Gap, Value } from './value.tsx'

type Series = Test['series'][number][number]
type Side = Series['sides'][number]
type Words = ReturnType<typeof useLanguage>

/** The rows are built when the reader opens them: on some pages they are nine tenths of the markup. */
function JobChart({ series, arm, names }: { series: Series; arm: string; names: string[] }) {
  const { language, t, path } = useLanguage()
  const [open, setOpen] = useState(false)
  const base = series.sides[0]?.arm ?? ''
  const points = series.rows.flatMap((row) => {
    const start = row.sides[base]?.value
    const end = row.sides[arm]?.value
    if (start === undefined || end === undefined) return []
    const change = row.sides[arm]?.change ?? (start === end ? 0 : undefined)
    const said =
      change === undefined ? `+${amounts(language, series.metric, [end])[0]}` : percent(language, change)
    return [{ row, change, said, pair: duel(language, series, [start, end]) }]
  })
  if (points.length === 0) return null
  const places = placesAcross(points.map((point) => point.change))
  return (
    <details className="plot k-fold" data-unwritten onToggle={(event) => setOpen(event.currentTarget.open)}>
      <summary>
        <span className="f-fold-title">
          {t(`Job by job (${points.length})`, `Tarefa por tarefa (${points.length})`)}
        </span>
        <Icon name="caret-down" />
      </summary>
      <div className="k-fold-body">
        <p>
          {t(
            'One dot per job. Left of the middle line the value fell, right of it the value rose.',
            'Um ponto por tarefa. À esquerda da linha do meio o valor caiu, à direita ele subiu.',
          )}
        </p>
        <div className="plot-list" tabIndex={0} role="region" aria-label={series.words.name[language]}>
          <div className="plot-line">
            <b>{t('Job', 'Tarefa')}</b>
            {names.map((name) => (
              <b key={name}>{name}</b>
            ))}
            <b>{t('Change', 'Mudança')}</b>
          </div>
          {(open ? points : []).map(({ row, said, pair }, place) => (
            <div className="plot-line" key={row.item}>
              <span>{row.href ? <Link to={path(row.href)}>{row.item}</Link> : row.item}</span>
              {pair.texts.map((text, index) => (
                <span className="plot-value" key={names[index]}>
                  {text}
                </span>
              ))}
              <span className="plot-value" data-mark={pair.small ? undefined : pair.marks[1]}>
                {said}
              </span>
              <i aria-hidden="true">
                <span style={{ left: `${places[place]}%` }} />
              </i>
            </div>
          ))}
        </div>
      </div>
    </details>
  )
}

function Range({ metric, from, to }: { metric: string; from?: number; to?: number }) {
  const { language, t } = useLanguage()
  if (from === undefined || to === undefined) return null
  const [low, high] = amounts(language, metric, [from, to])
  return (
    <span className="range">
      <span className="value">{low}</span> {t('to', 'a')} <span className="value">{high}</span>
    </span>
  )
}

const pairOf = (title: string, pair: Duel | undefined, gap: boolean): Column[] =>
  pair
    ? [
        {
          title,
          cells: ([0, 1] as const).map((index) => (
            <span className="figure" key={index}>
              <Value duel={pair} index={index} />
              {gap && <Gap duel={pair} index={index} noted />}
            </span>
          )),
        },
      ]
    : []

function columnsOf(series: Series, side: Side, { t, language }: Words): Column[] {
  const duels = statDuels(language, series, side)
  const stat = (name: Stat, title: string) => pairOf(title, duels[name], name === 'median' || name === 'mean')
  const spreads = [series.sides[0]?.spread, side.spread]
  const range = {
    title: t('Middle half', 'Metade do meio'),
    cells: spreads.map((spread, index) => (
      <Range key={index} metric={series.metric} from={spread?.p25} to={spread?.p75} />
    )),
  }
  return [
    ...stat('median', t('Median', 'Mediana')),
    ...stat('mean', t('Mean', 'Média')),
    range,
    ...stat('p90', t('9 in 10 below', '9 em 10 abaixo')),
    ...stat('best', t('Best', 'Melhor')),
    ...stat('worst', t('Worst', 'Pior')),
  ]
}

function Shift({ side }: { side: Side }) {
  const { t, language } = useLanguage()
  const { change, jobs } = side
  const range = change?.interval?.map((value) => percent(language, value))
  return (
    <p className="shift">
      {change?.typical !== undefined && (
        <span>
          {t('Typical change', 'Mudança típica')} <b>{percent(language, change.typical)}</b>
          {range && ` (${t('between', 'entre')} ${range.join(t(' and ', ' e '))})`}
        </span>
      )}
      <span>
        {int(language, jobs.better)} {t('better', jobs.better === 1 ? 'melhor' : 'melhores')},{' '}
        {int(language, jobs.worse)} {t('worse', jobs.worse === 1 ? 'pior' : 'piores')},{' '}
        {int(language, jobs.equal)} {t('the same', jobs.equal === 1 ? 'igual' : 'iguais')}
      </span>
    </p>
  )
}

const isProven = ({ change }: Side): boolean =>
  change?.verdict === 'improves' || change?.verdict === 'worsens'

function Distribution({ series, arm, names }: { series: Series; arm: string; names: string[] }) {
  const words = useLanguage()
  const { language } = words
  const side = series.sides.find((candidate) => candidate.arm === arm)
  if (!side?.spread || !series.sides[0]?.spread) return null
  return (
    <section className="distribution" data-chance={isProven(side) ? undefined : true}>
      <h4>{measureName(series.metric, language)}</h4>
      <p>
        {series.words.about[language]} {series.direction[language]}
      </p>
      <SideTable sides={names} columns={columnsOf(series, side, words)} />
      <Shift side={side} />
      <JobChart series={series} arm={arm} names={names} />
    </section>
  )
}

/** Every measure of a test for the two sides above, closed at first. */
export function Numbers(props: { series: Series[]; arm: string; names: string[]; about?: string }) {
  const { series, arm, names, about } = props
  const { t, language } = useLanguage()
  if (series.length === 0) return null
  const open = series.some(({ sides }) => {
    const side = sides.find((one) => one.arm === arm)
    return side?.spread && !isProven(side)
  })
  return (
    <Fold
      title={t('All the numbers', 'Todos os números')}
      note={[about, ...series.map((entry) => measureName(entry.metric, language))]
        .filter(Boolean)
        .join(' · ')}
    >
      {open && <p className="part-note">{NO_SIDE[language]}</p>}
      {series.map((entry) => (
        <Distribution key={entry.metric} series={entry} arm={arm} names={names} />
      ))}
    </Fold>
  )
}
