import type { ReactNode } from 'react'
import type { Tone } from '../figures/state.tsx'
import { vars } from '../kit/cx.ts'
import { Count } from '../kit/swap.tsx'
import './two-bars.css'

const WHOLE = 100

/** Shares under this are too small for a roll of clay, so a small tile stands for them. */
const SHORT = 0.09

/** Rounded by the change, so that the end of the bar and the badge beside it add up to a whole. */
const rounded = (value: number): number =>
  WHOLE + Math.sign(value - WHOLE) * Math.round(Math.abs(value - WHOLE))

/**
 * The same thing before and after as two rolls of clay on one scale: before is the whole and dark, after wears the
 * colour of the product. `most` is the longest bar beside which this one stands, in per cent of a whole.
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
    { id: 'before', name: before, value: WHOLE, clay: 'block' },
    { id: 'after', name: after, value: left, clay: 'pigment' },
  ]
  return (
    <span className="two-bars" data-tone={tone}>
      {bars.map(({ id, name, value, clay }) => (
        <span key={id} data-bar={id}>
          <span>{name}</span>{' '}
          <span style={vars({ '--share': value / most })}>
            <span className="k-groove" aria-hidden="true">
              <span className="k-roll" data-tone={clay} data-short={value / most < SHORT || undefined} />
            </span>{' '}
            <b>
              <Count>{`${rounded(value)}%`}</Count>
            </b>
          </span>{' '}
        </span>
      ))}
    </span>
  )
}
