import type { MetricColumn } from '../../../src/data/ledger.ts'
import { int, percent } from '../../../src/format.ts'
import { vars } from '../../kit/vars.ts'
import { useLanguage } from '../use-language.ts'
import type { Lead } from './data.server.ts'

/** Columns on each side of the middle line. */
const REACH = 36

type Dot = { item: string; change: number; column: number; row: number }

const doublings = (change: number): number => Math.log2(Math.max(0.02, 1 + change / 100))

/** Dots in columns that stand on one line. The middle is no change, and each edge is `reach` doublings away. */
function placed(points: Lead['points']): { dots: Dot[]; tallest: number; reach: number } {
  const farthest = Math.max(...points.map(({ change }) => Math.abs(doublings(change))))
  const reach = Math.max(0.5, Math.ceil(2 * farthest) / 2)
  const heights = new Map<number, number>()
  const dots = points
    .toSorted((a, b) => a.change - b.change)
    .map(({ item, change }) => {
      const near = Math.round((Math.abs(doublings(change)) / reach) * REACH)
      const column = Math.sign(change) * Math.max(1, near)
      const row = heights.get(column) ?? 0
      heights.set(column, row + 1)
      return { item, change, column, row }
    })
  return { dots, tallest: Math.max(...heights.values()), reach }
}

/** What a count says: English, Portuguese for many and for one. */
type Counted = [en: string, many: string, one: string]

const WAYS: Record<MetricColumn, [Counted, Counted]> = {
  cost: [
    ['cheaper with it', 'mais baratas com ela', 'mais barata com ela'],
    ['more expensive with it', 'mais caras com ela', 'mais cara com ela'],
  ],
  time: [
    ['faster with it', 'mais rápidas com ela', 'mais rápida com ela'],
    ['slower with it', 'mais lentas com ela', 'mais lenta com ela'],
  ],
  tokens: [
    ['shorter with it', 'menores com ela', 'menor com ela'],
    ['longer with it', 'maiores com ela', 'maior com ela'],
  ],
  lines: [
    ['shorter with it', 'menores com ela', 'menor com ela'],
    ['longer with it', 'maiores com ela', 'maior com ela'],
  ],
  steps: [
    ['with fewer steps', 'com menos passos', 'com menos passos'],
    ['with more steps', 'com mais passos', 'com mais passos'],
  ],
}

/** One dot per job: left of the line it took less with the tool, right of it more. */
export function Dots({ points, jobs, deciding }: Pick<Lead, 'points' | 'jobs' | 'deciding'>) {
  const { t, language } = useLanguage()
  if (points.length === 0 || !jobs) return null
  const { dots, tallest, reach } = placed(points)
  const [less, more] = WAYS[deciding]
  const said = (count: number, [en, many, one]: Counted): string => t(en, count === 1 ? one : many)
  const edge = (side: 1 | -1) =>
    `${side < 0 ? '-' : '+'}${int(language, Math.abs(100 * (2 ** (side * reach) - 1)))}%`
  return (
    <figure className="t-dots">
      <figcaption>
        <p data-state={jobs.better > 0 ? 'better' : 'same'}>
          <b>{int(language, jobs.better)}</b> {said(jobs.better, less)}
        </p>
        {jobs.equal > 0 && (
          <p>
            <b>{int(language, jobs.equal)}</b> {t('the same', jobs.equal === 1 ? 'igual' : 'iguais')}
          </p>
        )}
        <p data-state={jobs.worse > 0 ? 'worse' : 'same'}>
          <b>{int(language, jobs.worse)}</b> {said(jobs.worse, more)}
        </p>
      </figcaption>
      <div
        className="t-plot"
        aria-hidden="true"
        style={vars({ '--tallest': tallest, '--columns': 2 * REACH + 1 })}
      >
        {dots.map(({ item, change, column, row }) => (
          <i
            key={item}
            title={`${item}: ${percent(language, change)}`}
            style={vars({ '--x': column, '--y': row })}
          />
        ))}
      </div>
      <p className="t-axis" aria-hidden="true">
        <span>{edge(-1)}</span>
        <span>{t('no change', 'sem mudança')}</span>
        <span>{edge(1)}</span>
      </p>
    </figure>
  )
}
