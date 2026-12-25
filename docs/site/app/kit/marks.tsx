import type { ReactNode } from 'react'

export { Bold } from './bold.tsx'

const STROKE = 'M4 11C80 3 210 0 314 4C319 5 320 13 315 15C215 10 95 13 7 20C1 20 0 12 4 11Z'

const Stroke = () => (
  <svg viewBox="0 0 320 20" preserveAspectRatio="none" aria-hidden="true" focusable="false">
    <path d={STROKE} />
  </svg>
)

/** The hand-drawn pink stroke of bkunz.dev under some words; at most one in a title. */
export const Underlined = ({ children }: { children: ReactNode }) => (
  <span className="k-underlined">
    {children}
    <Stroke />
  </span>
)

/** A name beside a result: a little bolder, with the pink stroke, so that only the result has a filled mark. */
export const Named = ({ children }: { children: ReactNode }) => (
  <strong className="k-underlined k-named">
    {children}
    <Stroke />
  </strong>
)

/** The filled pink mark of bkunz.dev around one word, in bold; at most one in a title. */
export const Marked = ({ children }: { children: ReactNode }) => (
  <strong className="k-marked">{children}</strong>
)
