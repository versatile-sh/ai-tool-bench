import type { ReactNode } from 'react'
import type { Wording } from '../../../src/data/requests.server.ts'
import { percent } from '../../../src/format.ts'
import { Badge, State, Words } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { Answer } from '../../../src/data/scorecard.ts'
import type { Asked, Score } from './data.server.ts'
import { decisionWords, firstPartWords } from '../../../src/data/first-part.ts'
import { typicalWords } from '../../../src/data/typical.ts'
import { TYPICAL } from '../../../src/i18n/asked.ts'
import {
  COLOURS,
  headlineOf,
  isOpen,
  isSmall,
  sentenceOf,
  shareOf,
  stateOf,
  toneOf,
  type Said,
} from './words.ts'

type Language = ReturnType<typeof useLanguage>

const STYLES: Record<string, [en: string, pt: string]> = {
  short: ['short', 'curto'],
  middle: ['middle', 'médio'],
  detailed: ['detailed', 'detalhado'],
}

const styleOf = ({ style }: Wording, { t }: Language): string => t(...(STYLES[style] ?? [style, style]))

const after = (style: string): string => (style ? `, ${style}` : '')

/** One wording of a job as a person typed it, in a chat line, and the other ones on demand. */
function Chat({ asked }: { asked: Asked }) {
  const words = useLanguage()
  const { t } = words
  const [first, ...others] = asked.list
  if (!first) return null
  return (
    <div className="s-chat">
      <blockquote lang="en">{first.text.trim()}</blockquote>
      <p>
        {t(
          `${asked.job}, one of ${asked.jobs} jobs. Wording 1 of ${asked.list.length}${after(styleOf(first, words))}.`,
          `${asked.job}, uma de ${asked.jobs} tarefas. Jeito 1 de ${asked.list.length}${after(styleOf(first, words))}.`,
        )}
      </p>
      {others.length > 0 && (
        <details>
          <summary>
            {others.length === 1
              ? t('1 other way it was asked', 'Outro jeito de pedir')
              : t(`${others.length} other ways it was asked`, `Outros ${others.length} jeitos de pedir`)}
          </summary>
          {others.map((wording) => (
            <figure key={wording.id}>
              <blockquote lang="en">{wording.text.trim()}</blockquote>
              <figcaption>{styleOf(wording, words)}</figcaption>
            </figure>
          ))}
        </details>
      )}
    </div>
  )
}

/** What was asked and what counts as right, one short sentence each. */
export function Question({ score }: { score: Score }) {
  const { t, language } = useLanguage()
  const { task, items, asked } = score
  if (!task) return null
  const filled = (text: string): string => text.replace('{n}', String(asked?.jobs ?? items))
  return (
    <dl className="s-question">
      <div>
        <dt>{t('We asked', 'Pedimos')}</dt>
        <dd>
          {filled(task.asked[language])}
          {asked && <Chat asked={asked} />}
        </dd>
      </div>
      <div>
        <dt>{t('Right means', 'Certo é')}</dt>
        <dd>{task.right[language]}</dd>
      </div>
    </dl>
  )
}

/** Every percentage of the main measure, each with its name; only the first one is said outright. */
function counted({ answer }: Score, { t, language }: Language): [string, string][] {
  if (!answer) return []
  const { main, change, typical, median } = answer
  const rows: [string, number | undefined][] = [
    [
      main === 'price'
        ? t('All jobs together, the number above', 'Todas as tarefas juntas, o número acima')
        : t('All files together, the number above', 'Todos os arquivos juntos, o número acima'),
      change,
    ],
    [t('Typical case, each family counted once', 'Caso típico, cada família conta uma vez'), typical],
    [t('The case in the middle', 'O caso do meio'), median],
  ]
  return rows.flatMap(([name, value]) => (value === undefined ? [] : [[name, percent(language, value)]]))
}

export const lower = (text: string): string => text.charAt(0).toLowerCase() + text.slice(1)

/** What an answer says after its verdict: the number in the colour of its state, the bad news in red. */
export function Finding({ answer, said }: { answer: Answer; said: Said }) {
  const tone = toneOf(answer)
  const number = tone ? COLOURS[tone] : stateOf(answer)
  const [start, end] = said.bad ? said.after.split(said.bad) : [said.after]
  return (
    <>
      {said.before}
      <Words is={number}>{said.figure}</Words>
      {start}
      {said.bad && <Words is="bad">{said.bad}</Words>}
      {end}
    </>
  )
}

/** Whether the tool pays, in one sentence whose words of meaning carry their state. */
export function Verdict({ score }: { score: Score }) {
  const { t, language } = useLanguage()
  const { answer, task, unused, first, findings, idle } = score
  if (findings)
    return (
      <div className="s-head">
        <p className="s-verdict">
          <State is={findings.same ? 'good' : 'mid'}>{findings.word[language]}</State>
        </p>
        <p className="s-typical">{findings.sentence[language]}</p>
      </div>
    )
  if (unused)
    return (
      <>
        <p className="s-verdict">
          <State is="none">{t('No result about the tool', 'Sem resultado sobre a ferramenta')}</State>
        </p>
        <p className="s-unused">{unused[language]}</p>
      </>
    )
  if (!answer || !task) return null
  const said = sentenceOf(language, answer, task.kept[language])
  const noun = TYPICAL[task.items.en]
  return (
    <div className="s-head">
      <p className="s-verdict">
        <State is={stateOf(answer)} share={shareOf(language, answer)}>
          {headlineOf(answer)[language]}
        </State>
        : <Finding answer={answer} said={{ ...said, before: lower(said.before) }} />
        {first && <Badge>{(isOpen(answer) ? decisionWords : firstPartWords)(language, first)}</Badge>}
      </p>
      {answer.because && <p className="s-because">{answer.because[language]}</p>}
      {answer.leftOut && <p className="s-left">{answer.leftOut[language]}</p>}
      {idle && (
        <p className="s-typical">
          {idle.proven && idle.price > 0
            ? t(
                `An add-on costs something even when it does nothing: one that only brings a text about the sea made the same jobs ${percent(language, idle.price)} more expensive. A tool has to win that back first.`,
                `Um complemento custa algo mesmo sem fazer nada: um que só traz um texto sobre o mar deixou as mesmas tarefas ${percent(language, idle.price)} mais caras. A ferramenta precisa ganhar isso de volta primeiro.`,
              )
            : t(
                `A tool that does nothing changed the price by ${percent(language, idle.price)} and ${idle.waited ? 'the wait' : 'the time'} by ${percent(language, idle.time)} in this test: that much is chance.`,
                `Uma ferramenta que não faz nada mudou o preço em ${percent(language, idle.price)} e ${idle.waited ? 'a espera' : 'o tempo'} em ${percent(language, idle.time)} neste teste: tanto varia por acaso.`,
              )}
        </p>
      )}
      {noun && <p className="s-typical">{typicalWords(language, noun, answer)}</p>}
    </div>
  )
}

/** How the number was worked out, and what the reader should know about it. */
export function Counted({ score, why }: { score: Score; why?: ReactNode }) {
  const words = useLanguage()
  const { t } = words
  const { answer } = score
  return (
    <div className="s-counted">
      <h3>{t('How we counted', 'Como contamos')}</h3>
      <dl>
        {counted(score, words).map(([name, value]) => (
          <div key={name}>
            <dt>{name}</dt>
            <dd>{value}</dd>
          </div>
        ))}
      </dl>
      {answer?.loss !== undefined && (
        <p>
          {t(
            'Of what a test looks for: under 2% lost, we say almost all stay. From 2% to 10%, that some are lost. Above that, how many, such as 1 in 4.',
            'Do que o teste procura: perdendo menos de 2%, dizemos que quase não há perda. De 2% a 10%, que há alguma. Acima disso, quantos se perdem, como 1 em cada 4.',
          )}
        </p>
      )}
      {answer && isSmall(answer) && (
        <p>
          {t(
            'Below 1% we say almost no change, up or down. The numbers stay as measured.',
            'Abaixo de 1% dizemos quase nada muda, para mais ou para menos. Os números seguem como foram medidos.',
          )}
        </p>
      )}
      {why}
    </div>
  )
}
