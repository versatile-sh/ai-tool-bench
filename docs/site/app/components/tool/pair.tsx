import type { ReactNode } from 'react'
import { State } from '../../figures/state.tsx'
import { Count } from '../../kit/swap.tsx'
import { Roll } from '../roll.tsx'
import '../../figures/duel.css'

const SIDES = [
  { side: 'without', clay: 'block' },
  { side: 'with', clay: 'pigment' },
] as const

const RESULTS = { with: 'good', without: 'bad', same: undefined } as const

/**
 * One measure without and with a tool, as two rolls on one scale. The state of the result stands beside the side of
 * the tool; `doubt` is a gain that something else pays for, so it has no colour.
 */
export function Pair({
  label,
  names,
  values,
  better = 'same',
  difference,
  chance,
  doubt,
  note,
  share,
  best,
  missing,
}: {
  label: ReactNode
  names: [string, string]
  values?: [string, string]
  better?: 'without' | 'with' | 'same'
  difference?: string
  chance?: boolean
  doubt?: boolean
  note?: ReactNode
  /** The lengths of the two rolls, from 0 to 1. */
  share?: [number, number]
  best: string
  missing: string
}) {
  if (!values)
    return (
      <div className="f-cell f-duel" data-missing>
        <p className="f-label">{label}</p>
        <p className="f-missing">{missing}</p>
      </div>
    )
  const paid = doubt && better === 'with'
  const result = chance ? 'even' : paid ? undefined : RESULTS[better]
  const moved = better !== 'same' && difference
  return (
    <div className="f-cell f-duel" data-chance={chance || undefined}>
      <p className="f-label">{label}</p>
      <dl>
        {SIDES.map(({ side, clay }, index) => (
          <div key={side} data-side={side}>
            <dt>{names[index]}</dt>
            <dd>
              <b>
                <Count>{values[index] ?? ''}</Count>
              </b>
              {side === 'with' &&
                moved &&
                (result ? (
                  <State is={result}>
                    {result === 'good' && <span className="p-hidden">{best}: </span>}
                    {difference}
                  </State>
                ) : (
                  <small>{difference}</small>
                ))}
            </dd>
            {share && <Roll share={share[index] ?? 0} clay={clay} />}
          </div>
        ))}
      </dl>
      {note && <p className="f-note">{note}</p>}
    </div>
  )
}
