import type { CSSProperties, ReactNode } from 'react'
import type { Tone } from './state.tsx'
import { Underlined } from './marks.tsx'
import './states.css'
import './figures.css'

/** Where a number stands between two ends of a ruler, in per cent of its width. */
export const placeIn =
  (from: number, to: number) =>
  (value: number): number =>
    Math.round((10_000 * (Math.min(to, Math.max(from, value)) - from)) / (to - from || 1)) / 100

/** Custom properties for a style attribute, such as the place of a mark. */
export const styleOf = (vars: Record<`--${string}`, string | number>): CSSProperties => vars

/** The mark of a verdict. It only repeats in colour what the words beside it say. */
export const Dot = ({ tone = 'even' }: { tone?: Tone }) => (
  <i className="f-dot" data-tone={tone} aria-hidden="true" />
)

/** A verdict in one word with its mark. */
export const Verdict = ({ tone = 'even', children }: { tone?: Tone; children: ReactNode }) => (
  <span className="f-verdict" data-tone={tone}>
    <Dot tone={tone} />
    {children}
  </span>
)

/** A fine measuring ruler: a tick each `step`, a longer one each `long`, and a needle line at zero. */
export function Ruler({
  from,
  to,
  step,
  long = step * 5,
}: {
  from: number
  to: number
  step: number
  long?: number
}) {
  const place = placeIn(from, to)
  const first = Math.ceil(from / step)
  const ticks = Array.from(
    { length: Math.floor(to / step) - first + 1 },
    (_, index) => (first + index) * step,
  )
  return (
    <span className="f-ruler" aria-hidden="true">
      {ticks.map((tick) => (
        <i
          key={tick}
          data-long={tick % long === 0 || undefined}
          data-zero={tick === 0 || undefined}
          style={{ left: `${place(tick)}%` }}
        />
      ))}
    </span>
  )
}

/** One side of a measure: who it is, its number as text and as a size. */
export type Taking = { name: string; text: string; size: number }

/** One measure without and with a tool: two numbers with a line each, the difference and the verdict. */
export function Measure({
  name,
  note,
  without,
  own,
  difference,
  tone,
  verdict,
}: {
  name: string
  note?: string
  without: Taking
  own: Taking
  difference: string
  tone?: Tone
  verdict?: string
}) {
  const most = Math.max(without.size, own.size) || 1
  const sides = [without, own]
  return (
    <div className="f-measure" data-tone={tone}>
      <p className="f-name">
        {name}
        {note && <small>{note}</small>}
      </p>
      <dl className="f-sides">
        {sides.map((side, index) => (
          <div key={side.name} data-own={index === 1 || undefined}>
            <dt>{side.name}</dt>
            <dd>
              <span className="f-line" style={styleOf({ '--size': side.size / most })} aria-hidden="true" />
              <b>{side.text}</b>
            </dd>
          </div>
        ))}
      </dl>
      <p className="f-change">
        <b>{difference}</b>
        {verdict && <Verdict tone={tone}>{verdict}</Verdict>}
      </p>
    </div>
  )
}

export type Mark = { id: string; name: string; at: number; tone: Tone }

const CLOSE = 2.6

/** Marks that would cover each other are stacked, so that each one can be counted. */
export function stacked(
  marks: Mark[],
  place: (value: number) => number,
): (Mark & { x: number; level: number })[] {
  const last: number[] = []
  return marks
    .toSorted((a, b) => a.at - b.at)
    .map((mark) => {
      const x = place(mark.at)
      const free = last.findIndex((taken) => x - taken >= CLOSE)
      const level = free < 0 ? last.length : free
      last[level] = x
      return Object.assign({ x, level }, mark)
    })
}

/** The same measure over many projects, one mark for each, left of zero where the tool wins. */
export function Spread({
  marks,
  lower,
  higher,
  zero,
  summary,
}: {
  marks: Mark[]
  lower: string
  higher: string
  zero: string
  summary: string
}) {
  const reach = Math.max(10, ...marks.map(({ at }) => Math.abs(at)))
  const end = Math.ceil(reach / 10) * 10
  const place = placeIn(-end, end)
  const dots = stacked(marks, place)
  const levels = 1 + Math.max(0, ...dots.map(({ level }) => level))
  return (
    <figure className="f-spread">
      <figcaption>{summary}</figcaption>
      <div className="f-field" style={styleOf({ '--levels': levels })} role="img" aria-label={summary}>
        {dots.map(({ id, name, x, level, tone }) => (
          <i
            key={id}
            className="f-dot"
            data-tone={tone}
            title={name}
            style={styleOf({ '--x': `${x}%`, '--level': level })}
          />
        ))}
      </div>
      <Ruler from={-end} to={end} step={end / 20} long={end / 2} />
      <p className="f-ends" aria-hidden="true">
        <span>{lower}</span>
        <span>{zero}</span>
        <span>{higher}</span>
      </p>
    </figure>
  )
}

/** A range around its middle value, on a ruler that always shows zero. */
export function Interval({
  low,
  middle,
  high,
  tone,
  say,
  zero,
  summary,
}: {
  low: number
  middle: number
  high: number
  tone: Tone
  say: (value: number) => string
  zero: string
  summary: string
}) {
  const reach = Math.max(10, Math.abs(low), Math.abs(high))
  const end = Math.ceil(reach / 10) * 10
  const place = placeIn(-end, end)
  return (
    <figure className="f-interval">
      <figcaption>{summary}</figcaption>
      <div
        className="f-range"
        data-tone={tone}
        style={styleOf({
          '--low': `${place(low)}%`,
          '--high': `${place(high)}%`,
          '--middle': `${place(middle)}%`,
        })}
      >
        <span className="f-span" aria-hidden="true" />
        <i className="f-dot" data-tone={tone} aria-hidden="true" />
        <b className="f-at-middle">{say(middle)}</b>
        <span className="f-at-low">{say(low)}</span>
        <span className="f-at-high">{say(high)}</span>
      </div>
      <Ruler from={-end} to={end} step={end / 20} long={end / 2} />
      <p className="f-ends" aria-hidden="true">
        <span />
        <span>{zero}</span>
        <span />
      </p>
    </figure>
  )
}

export type Phased = { id: string; name: string; without: number; own: number }

/** The time of one job in its parts, without and with a tool: one pair of lines for each part. */
export function Phases({
  phases,
  without,
  own,
  say,
  note,
}: {
  phases: Phased[]
  without: string
  own: string
  say: (ms: number) => string
  note?: string
}) {
  const most = Math.max(1, ...phases.flatMap((phase) => [phase.without, phase.own]))
  return (
    <figure className="f-phases">
      {phases.map((phase) => (
        <div key={phase.id} className="f-measure">
          <p className="f-name">{phase.name}</p>
          <dl className="f-sides">
            {[
              [without, phase.without],
              [own, phase.own],
            ].map(([who, ms], index) => (
              <div key={who} data-own={index === 1 || undefined}>
                <dt>{who}</dt>
                <dd>
                  <span
                    className="f-line"
                    style={styleOf({ '--size': Number(ms) / most })}
                    aria-hidden="true"
                  />
                  <b>{say(Number(ms))}</b>
                </dd>
              </div>
            ))}
          </dl>
        </div>
      ))}
      {note && <figcaption>{note}</figcaption>}
    </figure>
  )
}

/** What one test found, at first sight: the verdict, its number, one sentence and what gets lost. */
export function AnswerBlock({
  tone,
  word,
  number,
  sentence,
  lost,
}: {
  tone: Tone
  word: string
  number?: string
  sentence: ReactNode
  lost?: string
}) {
  return (
    <div className="f-answer">
      <Verdict tone={tone}>{word}</Verdict>
      {number && (
        <p className="f-big">
          <Underlined>{number}</Underlined>
        </p>
      )}
      <p>{sentence}</p>
      {lost && <p className="f-lost">{lost}</p>}
    </div>
  )
}

/** A line of text that opens in place, without a frame. */
export const Fold = ({ label, children }: { label: ReactNode; children: ReactNode }) => (
  <details className="f-fold">
    <summary>{label}</summary>
    {children}
  </details>
)

export type Ranked = {
  id: string
  name: ReactNode
  /** A short line of further numbers under the name. */
  facts?: string
  at: number
  value: string
  tone: Tone
  verdict: string
}

/**
 * Many tools or ways with one number and one verdict each, their marks on one shared ruler. `yard` draws a dotted
 * line where the yardstick stands, such as nothing installed.
 */
export function Ranking({
  rows,
  from,
  to,
  yard,
}: {
  rows: Ranked[]
  from: number
  to: number
  yard?: number
}) {
  const place = placeIn(from, to)
  return (
    <ul
      className="f-ranking"
      data-yard={yard !== undefined || undefined}
      style={styleOf({ '--zero': `${place(0)}%`, '--yard': `${place(yard ?? 0)}%` })}
    >
      {rows.map((row) => (
        <li key={row.id}>
          <span className="f-who">
            {row.name}
            {row.facts && <small>{row.facts}</small>}
          </span>
          <span className="f-track" aria-hidden="true">
            <i className="f-dot" data-tone={row.tone} style={{ left: `${place(row.at)}%` }} />
          </span>
          <b>{row.value}</b>
          <Verdict tone={row.tone}>{row.verdict}</Verdict>
        </li>
      ))}
    </ul>
  )
}
