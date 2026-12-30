import type { ReactNode } from 'react'
import { vars } from '../kit/cx.ts'
import { whenSeen } from './motion.tsx'
import { Mark } from './state.tsx'
import './duel.css'

export type Better = 'without' | 'with' | 'same'

type DuelProps = {
  label: ReactNode
  names: [string, string]
  values?: [string, string]
  better?: Better
  difference?: string
  chance?: boolean
  doubt?: boolean
  note?: ReactNode
  share?: [number, number]
  best?: string
  missing?: string
}

const SIDES = ['without', 'with'] as const
const DUEL_STATES = { with: 'better', without: 'worse', same: 'same' } as const
const DUEL_MARKS = { better: 'good', worse: 'bad', same: undefined } as const

/** One measure without and with a tool. Mark and difference stand on the side of the tool; `doubt` is a gain that something else pays for, so it has no colour. */
export function Duel({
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
}: DuelProps) {
  if (!values)
    return (
      <div className="f-cell f-duel" data-missing>
        <p className="f-label">{label}</p>
        <p className="f-missing">{missing}</p>
      </div>
    )
  const paid = doubt && better === 'with'
  const result = chance ? 'even' : paid ? undefined : DUEL_MARKS[DUEL_STATES[better]]
  return (
    <div className="f-cell f-duel" data-chance={chance || undefined}>
      <p className="f-label">{label}</p>
      <dl data-tone={result}>
        {SIDES.map((side, index) => {
          const moved = side === 'with' && better !== 'same'
          const state = moved && !paid ? DUEL_STATES[better] : 'same'
          return (
            <div key={side} data-side={side} data-state={state}>
              <dt>{names[index]}</dt>
              <dd>
                <b>{values[index]}</b>
                {moved && result && (
                  <span
                    {...(result === 'good' ? { role: 'img', 'aria-label': best } : { 'aria-hidden': true })}
                  >
                    <Mark is={result} />
                  </span>
                )}
                {moved && difference && <small>{difference}</small>}
              </dd>
              {share && (
                <i aria-hidden="true">
                  <i
                    className="k-grow"
                    ref={whenSeen}
                    style={vars({ '--share': `${Math.min(100, share[index] ?? 0)}%` })}
                  />
                </i>
              )}
            </div>
          )
        })}
      </dl>
      {note && <p className="f-note">{note}</p>}
    </div>
  )
}
