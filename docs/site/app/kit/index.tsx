import type { ReactNode } from 'react'
import { Link, NavLink, type To } from 'react-router'
import { vars } from './vars.ts'
import './kit.css'
import { Mark, type Tone } from './state.tsx'
import { sliding, whenSeen } from './motion.tsx'
import { slide } from './slider.ts'
import { Phosphor, type Drawing } from './phosphor.tsx'
import { ProgramMark } from './program-mark.tsx'

export { Figure, Mark, State, Words, type Tone } from './state.tsx'
export { Bar, easeHeight, Fold, glide, turning, whenSeen } from './motion.tsx'
export { Code, CommandLine, Ink } from './code.tsx'
export { Bold } from './bold.tsx'
export { Marked, Underlined } from './marks.tsx'
export { PageHead, Part } from './page.tsx'
export { ProgramMark } from './program-mark.tsx'
export { piecesOf, type Painted, type Piece } from './painted.ts'

type Heading = 'h2' | 'h3'

/** One part of a page without a frame: a thin title in the middle with its actions, a body and a foot. */
export function Panel({
  id,
  title,
  as: Title = 'h3',
  note,
  actions,
  foot,
  tool,
  children,
}: {
  id?: string
  title?: ReactNode
  as?: Heading
  note?: ReactNode
  actions?: ReactNode
  foot?: ReactNode
  tool?: string
  children: ReactNode
}) {
  return (
    <section className="k-panel" id={id} data-tool={tool}>
      {(title || actions) && (
        <header className="k-panel-head">
          <div className="k-panel-title">
            {title && <Title className="k-titled">{title}</Title>}
            {note && <p>{note}</p>}
          </div>
          {actions && <div className="k-actions">{actions}</div>}
        </header>
      )}
      <div className="k-panel-body">{children}</div>
      {foot && <footer className="k-panel-foot">{foot}</footer>}
    </section>
  )
}

/** Cells of equal width in one row, divided by hairlines. They fold on small screens. */
export function Cells({ columns, children }: { columns: 2 | 3 | 4; children: ReactNode }) {
  return (
    <div className="k-cells" data-columns={columns}>
      {children}
    </div>
  )
}

/** One cell: a small label above, a note under it. */
export function Cell({
  label,
  note,
  children,
}: {
  label?: ReactNode
  note?: ReactNode
  children: ReactNode
}) {
  return (
    <div className="k-cell">
      {label && <p className="k-label">{label}</p>}
      {children}
      {note && <p className="k-note">{note}</p>}
    </div>
  )
}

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
      <div className="k-cell k-duel" data-missing>
        <p className="k-label">{label}</p>
        <p className="k-missing">{missing}</p>
      </div>
    )
  const paid = doubt && better === 'with'
  const result = chance ? 'even' : paid ? undefined : DUEL_MARKS[DUEL_STATES[better]]
  return (
    <div className="k-cell k-duel" data-chance={chance || undefined}>
      <p className="k-label">{label}</p>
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
      {note && <p className="k-note">{note}</p>}
    </div>
  )
}

export type Tab = { to: To; label: ReactNode; count?: number | string; end?: boolean; current?: boolean }

const keyOf = (to: To): string => (typeof to === 'string' ? to : `${to.pathname ?? ''}${to.search ?? ''}`)

/** The tabs of a page. Each one is a link with its own address, chosen by it or by `current`; the actions of the page stand at the end of the row. */
export function Tabs({ items, label, actions }: { items: Tab[]; label: string; actions?: ReactNode }) {
  return (
    <div className="k-tabs">
      <nav aria-label={label} className="k-slider" ref={slide(label)} style={sliding(label)}>
        {items.map(({ to, end = false, current, label: name, count }) => {
          const inside = (
            <>
              {name}
              {count !== undefined && <small>{count}</small>}
            </>
          )
          return current === undefined ? (
            <NavLink key={keyOf(to)} to={to} end={end} prefetch="intent" preventScrollReset viewTransition>
              {inside}
            </NavLink>
          ) : (
            <Link
              key={keyOf(to)}
              to={to}
              aria-current={current ? 'page' : undefined}
              prefetch="intent"
              preventScrollReset
              viewTransition
            >
              {inside}
            </Link>
          )
        })}
        <i className="k-pill" aria-hidden="true" />
      </nav>
      {actions && <div className="k-actions">{actions}</div>}
    </div>
  )
}

export type Option = { value: string; label: ReactNode }

/** One choice out of a few, inside a panel. It works without a script when `value` is left out. */
export function Segmented({
  name,
  legend,
  options,
  value,
  onChange,
}: {
  name: string
  legend: string
  options: Option[]
  value?: string
  onChange?: (value: string) => void
}) {
  return (
    <fieldset className="k-seg k-slider" ref={slide(name)}>
      <legend>{legend}</legend>
      {options.map((option, index) => (
        <label key={option.value}>
          <input
            type="radio"
            name={name}
            value={option.value}
            {...(value === undefined
              ? { defaultChecked: index === 0 }
              : { checked: value === option.value, onChange: () => onChange?.(option.value) })}
          />
          {option.label}
        </label>
      ))}
      <i className="k-pill" aria-hidden="true" />
    </fieldset>
  )
}

/** Names with their values, in two columns that stay aligned. */
export function Facts({ items }: { items: [ReactNode, ReactNode][] }) {
  return (
    <dl className="k-facts">
      {items.map(([name, value], index) => (
        <div key={index}>
          <dt>{name}</dt>
          <dd>{value}</dd>
        </div>
      ))}
    </dl>
  )
}

/** A short state. The colour only repeats what the word says. */
export function Badge({ tone = 'plain', children }: { tone?: 'plain' | 'wait' | Tone; children: ReactNode }) {
  return (
    <span className="k-badge" data-tone={tone}>
      {tone !== 'plain' && <Mark is={tone === 'wait' ? 'none' : tone} />}
      {children}
    </span>
  )
}

/** A box that acts, with a drawing of what it does. The main one is black and ends with an arrow. */
export function Button({
  to,
  href,
  primary = false,
  icon,
  children,
}: {
  to?: string
  href?: string
  primary?: boolean
  icon?: Drawing | 'program'
  children: ReactNode
}) {
  const className = primary ? 'k-button k-primary' : 'k-button'
  const inside = (
    <>
      {icon === 'program' ? <ProgramMark /> : icon && <Phosphor name={icon} />}
      {children}
      {primary && <Phosphor name="arrow-right" />}
    </>
  )
  return to ? (
    <Link className={className} to={to} viewTransition>
      {inside}
    </Link>
  ) : (
    <a className={className} href={href}>
      {inside}
    </a>
  )
}
