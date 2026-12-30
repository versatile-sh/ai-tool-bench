import { useState } from 'react'
import { isSlight } from '../../../src/data/duel.ts'
import { toneOfChange } from '../../../src/data/tone.ts'
import { amount, decimal, int } from '../../../src/format.ts'
import { Segmented } from '../../figures/segmented.tsx'
import { State } from '../../figures/state.tsx'
import { BeforeAfter } from '../before-after.tsx'
import { useLanguage } from '../use-language.ts'
import {
  changeBetween,
  chosenLabel,
  rightIn,
  showsOf,
  sideLines,
  sizeOf,
  type Pair,
  type Shows,
  type Side,
} from './session.ts'
import { Turns } from './turns.tsx'

/** How much there was of what is shown, without and with the tool. */
function Size({ of, shows }: { of: Pair; shows: Shows }) {
  const { t, language } = useLanguage()
  const [without, own] = [sizeOf(shows, of.without), sizeOf(shows, of.with)]
  const change = changeBetween(without, own)
  const part = `${int(language, Math.abs(change))}%`
  const calls = (count: number) =>
    count === 1
      ? t('1 call', '1 chamada')
      : t(`${int(language, count)} calls`, `${int(language, count)} chamadas`)
  const words = (): string => {
    if (shows === 'calls') return t(`${calls(own)} against ${without}`, `${calls(own)} contra ${without}`)
    const slight = isSlight(change)
    if (shows === 'answer') {
      if (slight) return t('answer of the same length', 'resposta do mesmo tamanho')
      return change < 0
        ? t(`${part} shorter answer`, `resposta ${part} mais curta`)
        : t(`${part} longer answer`, `resposta ${part} mais longa`)
    }
    if (slight) return t('as many lines changed', 'as mesmas linhas alteradas')
    return change < 0
      ? t(`${part} fewer lines changed`, `${part} menos linhas alteradas`)
      : t(`${part} more lines changed`, `${part} mais linhas alteradas`)
  }
  return <State is={toneOfChange(change, rightIn(of.without) && !rightIn(of.with))}>{words()}</State>
}

/** Whether the hidden checks passed the work of both sessions. */
function Verdict({ of, name }: { of: Pair; name: string }) {
  const { t } = useLanguage()
  const [without, own] = [rightIn(of.without), rightIn(of.with)]
  if (own)
    return (
      <State is="good">
        {without ? t('both right', 'as duas certas') : t(`right only with ${name}`, `certa só com ${name}`)}
      </State>
    )
  return (
    <State is="bad">
      {without ? t(`wrong with ${name}`, `errada com ${name}`) : t('both wrong', 'as duas erradas')}
    </State>
  )
}

/** What the job cost with the tool over all its runs, of which the two shown sessions are the first. */
function Overall({ of, name }: { of: Pair; name: string }) {
  const { t, language } = useLanguage()
  const part = `${decimal(language, Math.abs(of.change_pct))}%`
  if (isSlight(of.change_pct))
    return t(
      `Over all its runs this job cost the same with ${name}.`,
      `Em todas as rodadas, esta custou o mesmo com ${name}.`,
    )
  return of.change_pct < 0
    ? t(
        `Over all its runs this job cost ${part} less with ${name}.`,
        `Em todas as rodadas, esta custou ${part} a menos com ${name}.`,
      )
    : t(
        `Over all its runs this job cost ${part} more with ${name}.`,
        `Em todas as rodadas, esta custou ${part} a mais com ${name}.`,
      )
}

/** What these two sessions cost. */
function Price({ of }: { of: Pair }) {
  const { t, language } = useLanguage()
  const change = changeBetween(of.without.price_usd, of.with.price_usd)
  const part = `${int(language, Math.abs(change))}%`
  const said = () => {
    if (isSlight(change)) return t('same price', 'mesmo preço')
    return change < 0
      ? t(`${part} cheaper`, `${part} mais barato`)
      : t(`${part} more expensive`, `${part} mais caro`)
  }
  const [own, without] = [of.with, of.without].map(({ price_usd }) =>
    amount(language, 'cost in dollars', price_usd),
  )
  return (
    <State is={toneOfChange(change, rightIn(of.without) && !rightIn(of.with))}>
      {t(`${said()}: ${own} against ${without}`, `${said()}: ${own} contra ${without}`)}
    </State>
  )
}

/** The request of one pair of sessions and what both of them did. */
function Shown({ of, shows, name }: { of: Pair; shows: Shows; name: string }) {
  const { t, language } = useLanguage()
  const lines = (side: Side) => sideLines(shows, side, language)
  return (
    <div className="y-session" data-shows={shows}>
      <p className="y-chosen">
        {t(
          'Chosen by price alone, first run shown. Typical is the job nearest to the total.',
          'Escolhidas só pelo preço, na primeira rodada. A típica é a mais perto do total.',
        )}{' '}
        <Overall of={of} name={name} />
      </p>
      <figure className="y-request">
        <figcaption>
          {t('The request, in the words that were sent', 'O pedido, nas palavras enviadas')}
        </figcaption>
        <blockquote lang="en">{of.request}</blockquote>
      </figure>
      <BeforeAfter
        pages={[
          {
            file: of.job,
            stretches: [{ kind: 'changed', before: lines(of.without), after: lines(of.with) }],
          },
        ]}
        before={t('Without', 'Sem')}
        after={t(`With ${name}`, `Com ${name}`)}
      />
    </div>
  )
}

const jobOf = ({ job }: Pair): string => job

/** One recorded pair of sessions for the same request, without and with the tool. */
export function Session({ pairs, tool, name }: { pairs: Pair[]; tool: string; name: string }) {
  const { t, language } = useLanguage()
  const [chosen, setChosen] = useState<string>()
  const pair = pairs.find(({ job }) => job === chosen) ?? pairs[0]
  if (!pair) return null
  return (
    <section className="y-block y-example k-card" aria-labelledby="y-example">
      <h2 id="y-example">{t('One real example', 'Um exemplo real')}</h2>
      <Turns of={pairs} keyOf={jobOf} chosen={pair.job}>
        {(of) => (
          <p className="y-badges">
            <Size of={of} shows={showsOf(tool, of)} />
            <Verdict of={of} name={name} />
            <Price of={of} />
          </p>
        )}
      </Turns>
      {pairs.length > 1 && (
        <Segmented
          name="session"
          legend={t('Example', 'Exemplo')}
          options={pairs.map((one) => ({ value: one.job, label: chosenLabel(language, one) }))}
          value={pair.job}
          onChange={setChosen}
        />
      )}
      <Turns of={pairs} keyOf={jobOf} chosen={pair.job}>
        {(of) => <Shown of={of} shows={showsOf(tool, of)} name={name} />}
      </Turns>
    </section>
  )
}
