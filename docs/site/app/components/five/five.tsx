import type { ReactNode } from 'react'
import { WITH_CATCH } from '../../../src/data/tone.ts'
import { Fold } from '../../figures/fold.tsx'
import { State } from '../../figures/state.tsx'
import { Phosphor, type Drawing } from '../../figures/drawing.tsx'
import { vars } from '../../kit/cx.ts'
import { Count } from '../../kit/swap.tsx'
import { valueOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Cell, Five as Strip, FiveId } from './numbers.ts'
import {
  besideWords,
  movedWords,
  nameOf,
  sentencesOf,
  STATES,
  TONES,
  UNITS,
  VERDICT_TONES,
  verdictWords,
} from './words.ts'
import './five.css'

const ICONS: Record<FiveId, Drawing> = {
  price: 'currency-circle-dollar',
  wait: 'clock',
  reasoned: 'brain',
  read: 'eye',
  written: 'feather',
  right: 'check-circle',
  factsRead: 'list-checks',
}

/** The soft ground that tells the groups apart; it says nothing about the result. */
const GROUPS: Record<FiveId, string> = {
  price: 'money',
  wait: 'time',
  reasoned: 'time',
  read: 'text',
  written: 'text',
  right: 'work',
  factsRead: 'work',
}

/** Shares under this are too small for a roll of clay, so a small tile stands for them. */
const SHORT = 0.09

/** The name of the right answers where a card is too narrow for the long one. */
const BRIEF_RIGHT = { en: 'Right', 'pt-br': 'Acertos' }

/** The side that a proven difference speaks for, the one without the tool first. */
const winnerOf = ({ state }: Cell): 0 | 1 | undefined =>
  state === 'better' ? 1 : state === 'worse' ? 0 : undefined

/** How much a side needs as a roll in its groove, dark without the tool; nothing at all leaves the groove empty. */
const Size = ({ share, own }: { share: number; own: boolean }) => (
  <i className="k-groove" style={vars({ '--share': share })} aria-hidden="true">
    {share > 0 && (
      <i className="k-roll" data-tone={own ? 'pigment' : 'block'} data-short={share < SHORT || undefined} />
    )}
  </i>
)

function Sides({ cell }: { cell: Cell }) {
  const { t, language } = useLanguage()
  const { id, sides } = cell
  if (!sides) return null
  const sizes = sides.map(({ value, of }) => (of ? value / of : value))
  const most = sides.some(({ of }) => of) ? 1 : Math.max(...sizes) || 1
  const winner = winnerOf(cell)
  return (
    <dl>
      {sides.map((side, index) => (
        <div key={index} data-side={index ? 'own' : 'without'}>
          <dt>{index ? t('With', 'Com') : t('Without', 'Sem')}</dt>
          <dd>
            {winner === index && (
              <span className="f5-wins">
                <Phosphor name="check-circle" />
                <span className="p-hidden">{t('better: ', 'melhor: ')}</span>
              </span>
            )}
            <Count>{valueOf(language, id, side)}</Count>
          </dd>
          <Size share={(sizes[index] ?? 0) / most} own={index === 1} />
        </div>
      ))}
    </dl>
  )
}

function Panel({ cell, title, brief }: { cell: Cell; title: string; brief?: boolean }) {
  const { t, language } = useLanguage()
  const { id, state } = cell
  const moved = movedWords(language, cell)
  const unit = UNITS[id]?.[language]
  const beside = moved && besideWords(language, cell)
  const quiet = brief ? 'p-hidden' : undefined
  return (
    <li
      className="k-slab"
      data-group={GROUPS[id]}
      data-missing={state === 'missing' || undefined}
      title={brief ? [unit, beside].filter(Boolean).join(' · ') || undefined : undefined}
    >
      <p className="f5-name">
        <Phosphor name={ICONS[id]} />
        <b>{title}</b>
        {unit && (
          <small className={quiet}>
            {unit}
            {cell.averaged && t(', average of all jobs', ', média de todas as tarefas')}
          </small>
        )}
      </p>
      <p className="f5-moved">
        <State is={TONES[state]}>{moved ?? STATES[state][language]}</State>{' '}
        {beside && <small className={quiet}>{beside}</small>}
      </p>
      <Sides cell={cell} />
    </li>
  )
}

function Meaning({ of: five }: { of: Strip }) {
  const { t, language } = useLanguage()
  const { cells, typical, whole } = five
  const jobs = cells.length > 2
  return (
    <Fold title={t('What these numbers mean', 'O que estes números querem dizer')}>
      <ul className="f5-meaning">
        {whole && (
          <li>
            {t('Whole jobs with everything right: ', 'Tarefas inteiras com tudo certo: ')}
            {t(
              `${valueOf(language, 'right', whole[0])} without, ${valueOf(language, 'right', whole[1])} with.`,
              `${valueOf(language, 'right', whole[0])} sem, ${valueOf(language, 'right', whole[1])} com.`,
            )}
          </li>
        )}
        {jobs && (
          <>
            <li>
              {typical
                ? t(
                    'A change is the one of a typical job, as everywhere on this page. The amounts below it are the average of all jobs, so the two can differ a little. What came out right counts all jobs.',
                    'A mudança é a de uma tarefa típica, como em toda esta página. Os valores abaixo dela são a média de todas as tarefas, por isso os dois podem diferir um pouco. O que saiu certo conta todas as tarefas.',
                  )
                : t(
                    'Every number is the average of one job, so a change can differ a little from the one of a typical job. Right answers count all jobs.',
                    'Cada número é a média de uma tarefa, por isso a mudança pode diferir um pouco da de uma tarefa típica. Respostas certas contam todas as tarefas.',
                  )}
            </li>
            <li>
              {t(
                'Wait is only the time in which Claude works on an answer. The time of commands is not in it. Rounds in which the computer was busy are left out.',
                'Espera é só o tempo em que o Claude trabalha na resposta. O tempo dos comandos fica de fora. Rodadas com o computador ocupado também.',
              )}
            </li>
            <li>
              {t(
                'Reasoning is what Claude thinks before it answers. It is counted in tokens and not in seconds, because reasoning and answer arrive together and their times cannot be told apart.',
                'Raciocínio é o que o Claude pensa antes de responder. É contado em tokens e não em segundos, porque raciocínio e resposta chegam juntos e não dá para separar os tempos.',
              )}
            </li>
          </>
        )}
        <li>
          {t(
            'Tokens are pieces of words. Everything read and written is paid by them.',
            'Tokens são pedaços de palavras. Tudo o que é lido e escrito é pago por eles.',
          )}
        </li>
        <li>
          {t(
            'The small numbers under a change are its range: where the change of a typical job or text probably lies. For right answers it is in points, out of 100.',
            'Os números pequenos embaixo de uma mudança são a faixa dela: onde provavelmente fica a mudança de uma tarefa ou de um texto típico. Nas respostas certas ela está em pontos, de 100.',
          )}
        </li>
        <li>
          {t(
            'Green and red are proven. Yellow is a difference that luck can explain, or no real change. Grey stays as good. Fewer right answers never win, however cheap or fast.',
            'Verde e vermelho têm prova. Amarelo é uma diferença que a sorte explica, ou nenhuma mudança real. Cinza continua tão bom. Menos respostas certas nunca ganha, por mais barato ou rápido que seja.',
          )}
        </li>
      </ul>
    </Fold>
  )
}

/** The numbers of a test against nothing installed, side by side, under one computed answer. */
export function Five({
  of: five,
  name,
  lead,
  said,
  brief,
}: {
  of: Strip
  name: string
  /** What the numbers are of, above the answer. */
  lead?: ReactNode
  /** The page says who is better right above, in the same colour. */
  said?: boolean
  /** Only names, changes and bars are seen, beside a key of the colours; units and reasons are heard, and shown by the pointer. */
  brief?: boolean
}) {
  const { language } = useLanguage()
  const { cells, verdict, caught } = five
  return (
    <section className="f5" data-count={cells.length}>
      {lead && <p className="f5-lead">{lead}</p>}
      {!said && (
        <p className="f5-verdict">
          <State is={VERDICT_TONES[verdict]}>{verdictWords(language, five, name)}</State>
          {caught && (
            <>
              <span className="p-hidden">,</span> <State is="even">{WITH_CATCH[language]}</State>
            </>
          )}
        </p>
      )}
      {!brief && <p className="f5-say">{sentencesOf(language, five, name).join(' ')}</p>}
      <ul className="f5-cells">
        {cells.map((cell) => (
          <Panel
            key={cell.id}
            cell={cell}
            title={brief && cell.id === 'right' ? BRIEF_RIGHT[language] : nameOf(five, cell)[language]}
            brief={brief}
          />
        ))}
      </ul>
      {!brief && <Meaning of={five} />}
    </section>
  )
}
