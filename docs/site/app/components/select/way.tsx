import type { ReactNode } from 'react'
import type { Words } from '../../../src/data/status.ts'
import { Fold } from '../../figures/fold.tsx'
import type { Tone } from '../../figures/state.tsx'
import { vars } from '../../kit/cx.ts'
import { Badge } from '../../kit/marks.tsx'
import { PROGRAM_ID } from '../../../src/data/program.ts'
import { useLanguage } from '../use-language.ts'
import type { When as Whose } from './gains.server.ts'
import './way.css'

export const WHOLE = 100

export const HOW: Record<Whose['how'], Words> = {
  on: { en: 'On by itself', 'pt-br': 'Liga sozinho' },
  start: { en: 'On after start', 'pt-br': 'Liga depois do start' },
  asks: { en: 'Asks you first', 'pt-br': 'Pergunta antes' },
  switch: { en: 'You switch it on', 'pt-br': 'Você liga' },
}

export const LOSES_SOME: Words = { en: 'loses some', 'pt-br': 'perde algo' }

export const STARTED: Words = {
  en: `“On after start”: run \`${PROGRAM_ID} start\` once.`,
  'pt-br': `“Liga depois do start”: rode \`${PROGRAM_ID} start\` uma vez.`,
}

/** The one word that says who starts a way. */
export function Turn({ how }: { how: Whose['how'] }) {
  const { language } = useLanguage()
  return <Badge>{HOW[how][language]}</Badge>
}

/** The version that has a way. */
export function Version({ of: { version, out } }: { of: Whose }) {
  const { t } = useLanguage()
  return (
    <p className="way-version">
      {out
        ? t(`${version}, out now`, `${version}, já disponível`)
        : t(`${version}, the next version`, `${version}, a próxima versão`)}
    </p>
  )
}

/** Before and after on one scale: the whole as a grey bar, and under it what is left or comes on top. */
function Pair({ after, most, tone }: { after: number; most: number; tone: Tone }) {
  return (
    <span className="way-pair" data-tone={tone} aria-hidden="true">
      <i style={vars({ '--share': WHOLE / most })} />
      <i style={vars({ '--share': after / most })} />
    </span>
  )
}

type Shown = {
  name: ReactNode
  /** Where the number is true, under the name. */
  state?: ReactNode
  /** What is left after, in per cent of before. */
  after?: number
  most?: number
  tone: Tone
  number: ReactNode
  /** Why the number is not green, beside it. */
  reason?: ReactNode
}

/** One way of saving: its pair, its number and its state on a row, and everything else behind a click. */
export function Way({
  name,
  state,
  after,
  most = WHOLE,
  tone,
  number,
  reason,
  children,
}: Shown & {
  children: ReactNode
}) {
  return (
    <li>
      <Fold title={<Row {...{ name, state, after, most, tone, number, reason }} />}>{children}</Fold>
    </li>
  )
}

/** The row of a way, also where there is nothing more behind it. */
export function Row({ name, state, after, most = WHOLE, tone, number, reason }: Shown) {
  return (
    <span className="way">
      <span className="way-name">
        {name} {state}
      </span>{' '}
      {after !== undefined && <Pair after={after} most={most} tone={tone} />}{' '}
      <span className="way-result">
        <b className="way-number" data-tone={tone}>
          {number}
        </b>{' '}
        {reason && <small>{reason}</small>}
      </span>
    </span>
  )
}
