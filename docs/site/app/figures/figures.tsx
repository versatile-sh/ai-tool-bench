import type { ReactNode } from 'react'
import type { Tone } from './state.tsx'
import { vars } from '../kit/cx.ts'
import './states.css'
import './figures.css'

/** Where a number stands between two ends of a ruler, in per cent of its width. */
export const placeIn =
  (from: number, to: number) =>
  (value: number): number =>
    Math.round((10_000 * (Math.min(to, Math.max(from, value)) - from)) / (to - from || 1)) / 100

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
              <span className="f-line" style={vars({ '--size': side.size / most })} aria-hidden="true" />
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
