import type { ReactNode } from 'react'
import { State, type Tone } from '../../figures/state.tsx'
import { vars } from '../../kit/cx.ts'
import { Copy } from '../copy.tsx'
import './three-sides.css'

/** One more number of a side. A tone puts it on a badge. */
export type Beside = { name: string; value: string; tone?: Tone | undefined }

/** One side of a comparison: its bar, the number that decides, and what else changed. */
export type Compared = {
  id: string
  name: string
  /** From 0 to 1: how much of the bar is full. */
  share: number
  value: string
  tone?: Tone | undefined
  beside: Beside[]
}

/** Any three sides under each other, each with its bar and its price. */
export function ThreeSides({ title, note, sides }: { title: string; note?: string; sides: Compared[] }) {
  return (
    <figure className="ts">
      <figcaption>{title}</figcaption>
      <ul>
        {sides.map(({ id, name, share, value, tone, beside }) => (
          <li key={id} data-tone={tone}>
            <b className="ts-name">{name}</b>{' '}
            <span className="ts-bar" style={vars({ '--share': share })} aria-hidden="true">
              <i />
            </span>
            <b className="ts-value">{value}</b>
            <dl>
              {beside.map((one) => (
                <div key={one.name}>
                  <dt>{one.name}</dt>
                  <dd>{one.tone ? <State is={one.tone}>{one.value}</State> : one.value}</dd>
                </div>
              ))}
            </dl>
          </li>
        ))}
      </ul>
      {note && <p>{note}</p>}
    </figure>
  )
}

/** The sentence that does the work of a skill, ready to copy, with what it costs right below it. */
export function PlainSentence({
  title,
  sentence,
  meaning,
  proven,
  children,
}: {
  title: string
  sentence: string
  /** The sentence in the language of the page, where that is not English. */
  meaning?: string | undefined
  /** What is proven about it. */
  proven: string
  children: ReactNode
}) {
  return (
    <div className="ts-sentence">
      <h3>{title}</h3>
      <div>
        <blockquote lang="en">{sentence}</blockquote>
        <Copy text={sentence} />
      </div>
      {meaning && <p>{meaning}</p>}
      <p>{children}</p>
      <small>{proven}</small>
    </div>
  )
}
