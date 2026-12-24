import type { ReactNode } from 'react'
import type { Tone as Result } from '../../src/data/tone.ts'
import './states.css'

/** The colour of a result, by the one rule of the site; the last three are older names for yellow and for no colour. */
export type Tone = Result | 'mid' | 'same' | 'unknown'

/** How far a recording is behind a state that is not clear yet: the filled part and its words. */
export type Share = { part: number; said?: string }

/** A ring that is filled as far as the recording is. */
function Ring({ part }: { part: number }) {
  return (
    <>
      <circle className="k-track" cx="8" cy="8" r="6.5" />
      <circle
        className="k-filled"
        cx="8"
        cy="8"
        r="6.5"
        pathLength="100"
        strokeDasharray={`${100 * part} 100`}
        transform="rotate(-90 8 8)"
      />
    </>
  )
}

/** The dot of a state. It repeats the words beside it, so only a ring with a share of its own is read out. */
export function Mark({ is, share }: { is: Tone; share?: Share }) {
  const ring = (is === 'even' || is === 'unknown') && share !== undefined && share.part > 0
  const said = ring ? share.said : undefined
  return (
    <svg
      className="k-mark"
      data-tone={is}
      data-full={(!ring && is !== 'none') || undefined}
      viewBox="0 0 16 16"
      focusable="false"
      {...(said ? { role: 'img', 'aria-label': said } : { 'aria-hidden': true })}
    >
      {ring ? (
        <Ring part={share.part} />
      ) : (
        <circle
          cx="8"
          cy="8"
          r={is === 'none' ? 6.5 : 8}
          strokeDasharray={is === 'none' ? '2.6 1.5' : undefined}
        />
      )}
    </svg>
  )
}

type Stated = { is: Tone; share?: Share; children: ReactNode }

/** A verdict: its dot and its word. */
export function State({ is, share, children }: Stated) {
  return (
    <span className="k-state" data-tone={is}>
      <Mark is={is} share={share} />
      <span>{children}</span>
    </span>
  )
}

/** The few words of a sentence that carry its meaning, on a stroke of the colour of their state. */
export function Words({ is, children }: { is: Tone; children: ReactNode }) {
  return (
    <b className="k-words" data-tone={is}>
      {children}
    </b>
  )
}

/** A number with its state: what it measures above, the number with the icon, a word under it. */
export function Figure({
  is,
  value,
  label,
  note,
}: {
  is: Tone
  value: ReactNode
  label?: ReactNode
  note?: ReactNode
}) {
  return (
    <p className="k-figure" data-tone={is}>
      {label && <span className="k-label">{label}</span>}
      <b>
        <Mark is={is} />
        {value}
      </b>
      {note && <span className="k-figure-note">{note}</span>}
    </p>
  )
}
