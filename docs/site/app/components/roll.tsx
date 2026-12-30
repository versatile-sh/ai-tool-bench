import { cx, vars } from '../kit/cx.ts'
import { playOnce } from '../kit/play-once.ts'
import '../kit/styles/stage.css'
import './roll.css'

/** Shares under this are too small for a roll of clay, so a small tile stands for them. */
const SHORT = 0.09

/** Whose length a roll is: dark is the side without a tool, the colour of the product is the tool, and any other side is plain. */
export type RollClay = 'block' | 'pigment' | undefined

/** A share from 0 to 1 as a roll of clay in its groove. It rolls in once, when it is first seen; a new share only changes its length. */
export function Roll({ share, clay, className }: { share: number; clay?: RollClay; className?: string }) {
  const part = Math.min(1, Math.max(0, share))
  return (
    <span
      className={cx('roll k-groove', className)}
      style={vars({ '--share': part })}
      aria-hidden="true"
      ref={playOnce}
    >
      {part > 0 && <span className="k-roll" data-tone={clay} data-short={part < SHORT || undefined} />}
    </span>
  )
}
