import type { ReactNode } from 'react'
import type { Tone } from '../kit/index.tsx'
import { vars } from '../kit/vars.ts'
import './two-bars.css'

const WHOLE = 100

/** Rounded by the change, so that the end of the bar and the badge beside it add up to a whole. */
const rounded = (value: number): number =>
  WHOLE + Math.sign(value - WHOLE) * Math.round(Math.abs(value - WHOLE))

/**
 * The same thing before and after as two bars on one scale: before is the whole, after carries the colour of the
 * result. `most` is the longest bar beside which this one stands, in per cent of a whole.
 */
export function TwoBars({
  before,
  after,
  left,
  tone,
  most = WHOLE,
}: {
  before: ReactNode
  after: ReactNode
  left: number
  tone: Tone
  most?: number
}) {
  const bars = [
    { id: 'before', name: before, value: WHOLE },
    { id: 'after', name: after, value: left },
  ]
  return (
    <span className="two-bars" data-tone={tone}>
      {bars.map(({ id, name, value }) => (
        <span key={id} data-bar={id}>
          <span>{name}</span>{' '}
          <span style={vars({ '--share': value / most })}>
            <i aria-hidden="true" /> <b>{rounded(value)}%</b>
          </span>{' '}
        </span>
      ))}
    </span>
  )
}
