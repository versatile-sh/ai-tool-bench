import type { ReactNode } from 'react'
import { Code } from '../../figures/code.tsx'
import { State, type Tone } from '../../figures/state.tsx'
import { int } from '../../../src/format.ts'
import { useLanguage } from '../use-language.ts'
import type { Sample, SampleSide } from './data.server.ts'
import './sample.css'

/** How much the size with the tool differs from the one without, as a row says it. */
export type Delta = { said: string; tone?: Tone }

type HalfProps = { side: SampleSide; label: string; delta?: ReactNode; facts?: ReactNode; missing?: string }

function Half({ side, label, delta, facts, missing }: HalfProps) {
  const { language } = useLanguage()
  return (
    <figure>
      <figcaption>
        <span>{label}</span>
        {side.value !== undefined && <b>{int(language, side.value)} tokens</b>}
        {delta}
        {facts && <small>{facts}</small>}
      </figcaption>
      {side.code && <Code of={side.code} label={label} />}
      {missing && <p className="no-text">{missing}</p>}
    </figure>
  )
}

/** A few lines of one item without and with the tool; what the tool no longer has is marked on the original. */
export function SamplePair({
  sample,
  name,
  kept,
  delta,
}: {
  sample: Sample
  name: string
  kept: string
  /** Said beside the sizes where a text is missing and the two cannot be compared by eye. */
  delta?: Delta
}) {
  const { t, language } = useLanguage()
  const { wanted, without, with: own } = sample
  const gone = own.facts === undefined || wanted === undefined ? undefined : wanted - own.facts
  const neither = without.withheld && own.withheld
  const hidden = without.withheld ?? own.withheld
  const missing = (side: SampleSide, en: string, pt: string): string | undefined =>
    neither || !side.withheld
      ? undefined
      : t(
          `The text ${en} ${side.withheld.en}, so it is not published.`,
          `O texto ${pt} ${side.withheld['pt-br']}, então não é publicado.`,
        )
  const lost = (count: number): string => {
    const said = t(
      `${int(language, count)} lost`,
      count === 1 ? '1 perdido' : `${int(language, count)} perdidos`,
    )
    if (without.withheld) return said
    return `${said}${t(', marked in the original', count === 1 ? ', marcado na original' : ', marcados na original')}`
  }
  return (
    <div className="s-sample">
      <Half
        side={without}
        label={t('Without', 'Sem')}
        facts={wanted === undefined ? undefined : `${int(language, wanted)} ${kept}`}
        missing={missing(without, `without ${name}`, `sem ${name}`)}
      />
      <Half
        side={own}
        label={name}
        delta={
          hidden && delta && (delta.tone ? <State is={delta.tone}>{delta.said}</State> : <b>{delta.said}</b>)
        }
        facts={
          gone === undefined ? undefined : (
            <State is={gone > 0 ? 'bad' : 'good'}>
              {gone > 0 ? lost(gone) : t('nothing lost', 'nada se perde')}
            </State>
          )
        }
        missing={missing(own, `with ${name}`, `com ${name}`)}
      />
      {neither && hidden && (
        <p className="no-text">
          {t(
            `Neither text is published: each ${hidden.en}.`,
            `Nenhum dos dois textos é publicado: cada um ${hidden['pt-br']}.`,
          )}
        </p>
      )}
    </div>
  )
}
