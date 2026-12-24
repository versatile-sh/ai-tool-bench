import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { Bold, Fold, Part, State } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { CallRow, PastedRow, Select } from './data.server.ts'
import { Goes } from './parts.tsx'
import { TodayCounts } from './today.tsx'
import { countWords, LIST, mostWords, saidOf, STANDINGS, type Said, type Standing } from './words.ts'

const LOSES = new Set(['no-quality', 'loses-in-whole-jobs'])

/** What came out of a call in one badge: how much it saves, or why it is off. */
function Badge({ row: { standing, reason, brief, no } }: { row: CallRow }) {
  const { language } = useLanguage()
  if (standing !== 'off' && brief)
    return (
      <State is="good">
        {brief.number[language]} {brief.of[language]}
      </State>
    )
  return <State is={LOSES.has(reason) ? 'bad' : 'mid'}>{no[language]}</State>
}

type CallsProps = { rows: (CallRow | PastedRow)[]; label: string; short?: boolean }

/** Calls, each with one badge, the reason in one line and the way to its test; `short` leaves out a reason that the group gives for all. */
function Calls({ rows, label, short }: CallsProps) {
  const { t, language, path } = useLanguage()
  return (
    <ul className="sel-calls" aria-label={label}>
      {rows.map((row) => {
        const { id, typed, test, why, standing } = row
        const pasted = 'text' in row ? row.text[language] : undefined
        return (
          <li key={id}>
            <p className="sel-call">
              {typed ? (
                <code>{typed[language]}</code>
              ) : (
                <b>{pasted ?? t('Start of a session', 'Começo de uma sessão')}</b>
              )}{' '}
              <Goes {...row} />
            </p>
            <p className="sel-badges">
              <Badge row={row} />{' '}
              {pasted && standing !== 'off' && (
                <State is={STANDINGS[standing].tone}>{countWords(standing, 1)[language]}</State>
              )}
            </p>
            <p className="sel-why">
              {!short && <Bold>{why[language]}</Bold>}{' '}
              {test && (
                <Link to={path(test.href)}>
                  {t('The test', 'O teste')}: {test.name[language]}
                </Link>
              )}
            </p>
          </li>
        )
      })}
    </ul>
  )
}

type GroupProps = { standing: Standing; count: number; near?: number; note: string; children?: ReactNode }

function Group({ standing, count, near, note, children }: GroupProps) {
  const { language } = useLanguage()
  return (
    <section className="sel-group" id={standing}>
      <header>
        <h3>
          <State
            is={count === 0 ? 'none' : STANDINGS[standing].tone}
            share={near === undefined ? undefined : { part: near }}
          >
            {int(language, count)} {countWords(standing, count)[language]}
          </State>
        </h3>
        <p>{note}</p>
      </header>
      {children}
    </section>
  )
}

/** What it does with a text that a person pastes. No command prints such a text, so these are no calls. */
function Pasted({ rows }: { rows: PastedRow[] }) {
  const { t } = useLanguage()
  if (rows.length === 0) return null
  return (
    <Part
      id="pasted"
      title={t('Text that you paste', 'Texto que você cola')}
      say={t(
        'No command prints such a text, so only a recording in which somebody pasted one decides. Where something gets lost, it asks you first.',
        'Nenhum comando imprime um texto assim, então só decide uma gravação em que alguém colou um texto desses. Onde algo se perde, ele pergunta antes.',
      )}
    >
      <Calls rows={rows} label={t('Text that you paste', 'Texto que você cola')} />
    </Part>
  )
}

/** Everything that our own tool knows, by where it stands today: the pasted texts first, then the calls. */
export function CallList({
  counts,
  commands,
  pasted,
  near,
  on,
  asks,
  waits,
  off,
  questions,
  most,
}: Omit<Select, 'examples' | 'tools'>) {
  const { t, language, path } = useLanguage()
  const [all, asked] = [int(language, commands.all), int(language, questions)]
  const rows: Record<Said, CallRow[]> = { on, asks, waits }
  const notes: Record<Said, string> = {
    on:
      commands.on === 0
        ? t(
            'No call has passed every question yet, so every command runs as it is.',
            'Nenhuma chamada passou em todas as perguntas ainda, então todo comando roda como sempre.',
          )
        : t('Every question got a yes.', 'Toda pergunta teve sim como resposta.'),
    asks: t(
      'Cheaper whole jobs, but the text loses something. It never decides that for you.',
      'Tarefas inteiras mais baratas, mas o texto perde algo. Ele nunca decide isso por você.',
    ),
    waits: t(
      'Shorter, and nothing is lost. What is missing is a test with whole jobs.',
      'Mais curto, e nada se perde. O que falta é um teste com tarefas inteiras.',
    ),
  }
  const calls = (
    <Part
      id="commands"
      title={t('Commands', 'Comandos')}
      say={
        <>
          {t(`It knows ${all}. `, `Ele conhece ${all}. `)}
          {most !== undefined && mostWords(language, most)}
        </>
      }
    >
      {saidOf(commands).map((standing) => (
        <Group
          key={standing}
          standing={standing}
          count={commands[standing]}
          near={near}
          note={notes[standing]}
        >
          {rows[standing].length > 0 && (
            <Calls
              rows={rows[standing]}
              label={STANDINGS[standing].many[language]}
              short={standing === 'waits'}
            />
          )}
        </Group>
      ))}
      {off.length > 0 && (
        <Group
          standing="off"
          count={commands.off}
          note={t('The first question with a no decides.', 'A primeira pergunta com um não decide.')}
        >
          <div className="sel-reasons">
            {off.map(({ reason, no, who, rows: own }) => (
              <Fold
                key={reason}
                title={no[language]}
                note={who[language]}
                side={<b>{int(language, own.length)}</b>}
              >
                <Calls rows={own} label={no[language]} />
              </Fold>
            ))}
          </div>
        </Group>
      )}
    </Part>
  )
  return (
    <>
      <Part
        id={LIST}
        title={t('What it calls today', 'O que ele chama hoje')}
        say={
          <>
            <Link to={path('/best')}>
              {t(`One rule with ${asked} questions`, `Uma regra com ${asked} perguntas`)}
            </Link>
            {t(' decides about each call.', ' decide sobre cada chamada.')}
          </>
        }
      >
        <TodayCounts counts={counts} near={near} />
      </Part>
      <Pasted rows={pasted} />
      {calls}
    </>
  )
}
