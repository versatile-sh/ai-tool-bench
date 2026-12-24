import type { CSSProperties } from 'react'

type Vars = CSSProperties & Record<`--${string}`, string | number>

/** Hands values to the style sheet as custom properties. */
export const vars = (values: Vars): CSSProperties => values
