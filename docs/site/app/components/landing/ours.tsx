import { ProgramMark } from '../../figures/program-mark.tsx'
import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Button } from '../../kit/button.tsx'
import { clay } from '../../kit/clay-pieces.ts'
import { Clay } from '../../kit/clay.tsx'
import { State } from '../../figures/state.tsx'
import { Dot } from '../../figures/figures.tsx'
import { vars } from '../../kit/cx.ts'
import { Phosphor } from '../../figures/drawing.tsx'
import type { Tone } from '../../../src/data/tone.ts'
import { Named } from '../select/parts.tsx'
import { COUNTED, countWords, DOES, nextSaid, saidOf } from '../select/words.ts'
import { share } from '../score/words.ts'
import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { useLanguage } from '../use-language.ts'
import type { LandingData, Made } from './data.server.ts'
import { BECAUSE, STEPS, USE, WHY } from './program-words.ts'

const MOST = 10
/** How many of the things that it never calls stand here; its own page has all of them. */
const NEVER = 4

const TONES: Record<Made['standing'], Tone> = { on: 'good', asks: 'even', waits: 'even' }

/** The heights in pixels of a line for a pasted text, for the word over the commands and for one command. */
const [PASTE, CAPTION, ROW] = [66, 36, 36]

/** One line of the picture: its height, what stands on the left and, where it has a thread, how far it came. */
type Line = { id: string; size: number; standing?: Made['standing']; pasted?: true; body: ReactNode }

/**
 * What our own tool takes today, each a thread into one point: questions about code, the texts that a person pastes,
 * then the commands. Below it stands what it never calls; the commands that are off are a number.
 */
export function Ours({ ours, pasted, verdicts }: Pick<LandingData, 'ours' | 'pasted' | 'verdicts'>) {
  const { language, t, path } = useLanguage()
  if (!ours) return null
  const { counts, made } = ours
  const shown = made.length > MOST ? made.slice(0, MOST - 1) : made
  const rest = made.length - shown.length
  const words: Record<Made['standing'], string> = {
    on: t('on', 'ligada'),
    asks: t('asks first', 'pergunta antes'),
    waits: t('not on yet', 'ainda não'),
  }
  const onNext = t('on, next version', 'ligada na próxima versão')
  const questions = verdicts?.on.filter(({ question }) => question) ?? []
  const never = verdicts?.never ?? []
  const lines: Line[] = [
    ...questions.map(({ id, badge, next }): Line => ({
      id,
      size: PASTE,
      standing: 'on',
      pasted: true,
      body: (
        <>
          <b>{t('what breaks if I change this?', 'o que quebra se eu mudar isto?')}</b>
          <span data-tone="good">{badge[language]}</span>
          <small data-tone="good">{next ? onNext : words.on}</small>
        </>
      ),
    })),
    ...pasted.map(({ id, name, standing, change, next }): Line => ({
      id,
      size: PASTE,
      standing,
      pasted: true,
      body: (
        <>
          <b>{name[language]}</b>
          <span data-tone={TONES[standing]}>
            {t(`${share(language, change)} cheaper job`, `tarefa ${share(language, change)} mais barata`)}
          </span>
          <small data-tone={TONES[standing]}>
            {standing === 'on'
              ? next
                ? onNext
                : words.on
              : t('asks first: loses some', 'pergunta antes: perde algo')}
          </small>
        </>
      ),
    })),
    ...(pasted.length > 0 && shown.length > 0
      ? [{ id: 'caption', size: CAPTION, body: <small>{t('commands', 'comandos')}</small> }]
      : []),
    ...shown.map(({ id, typed, standing }): Line => ({
      id,
      size: ROW,
      standing,
      body: (
        <>
          <code>{typed[language]}</code>
          <small data-tone={TONES[standing]}>{words[standing]}</small>
        </>
      ),
    })),
    ...(rest > 0
      ? [{ id: 'rest', size: ROW, body: <small>{t(`and ${rest} more`, `e mais ${rest}`)}</small> }]
      : []),
  ]
  const listed = lines.reduce((sum, { size }) => sum + size, 0)
  const height = Math.max(listed, 3 * ROW)
  let top = (height - listed) / 2
  const placed = lines.map((line) => {
    const y = top + line.size / 2
    top += line.size
    return Object.assign({ y }, line)
  })
  return (
    <section className="lp-part lp-ours" aria-labelledby="lp-ours">
      <Clay piece={clay.leavesTiny} size="4rem" />
      <h2 id="lp-ours">{PROGRAM}</h2>
      <p>{DOES[language]}</p>
      <ol className="lp-steps">
        {STEPS.map((step) => (
          <li key={step.drawing}>
            <span aria-hidden="true">
              <Phosphor name={step.drawing} />
            </span>
            <p>{step[language]}</p>
          </li>
        ))}
      </ol>
      <p className="lp-why">
        <strong>{WHY[language]}</strong> {BECAUSE[language]}
      </p>
      {lines.length > 0 && (
        <div className="lp-flow" style={vars({ '--height': `${height}px` })}>
          <ul>
            {lines.map(({ id, size, pasted: large, body }) => (
              <li key={id} data-pasted={large} style={vars({ '--row': `${size}px` })}>
                {body}
              </li>
            ))}
          </ul>
          <svg viewBox={`0 0 100 ${height}`} preserveAspectRatio="none" aria-hidden="true" focusable="false">
            {placed.map(({ id, standing, pasted: large, y }) =>
              standing ? (
                <path
                  key={id}
                  data-standing={standing}
                  data-pasted={large}
                  d={`M0 ${y}C55 ${y} 55 ${height / 2} 100 ${height / 2}`}
                  vectorEffect="non-scaling-stroke"
                />
              ) : null,
            )}
          </svg>
          <p className="lp-hub">
            <span>{PROGRAM}</span>
            <i aria-hidden="true" />
            <span>Claude</span>
          </p>
        </div>
      )}
      {never.length > 0 && (
        <div className="lp-never">
          <h3>{t('What it never calls', 'O que ele nunca chama')}</h3>
          <ul>
            {never.slice(0, NEVER).map(({ id, name, tool, tone, badge, test }) => {
              const line = (
                <>
                  <Named name={name} tool={tool} /> <State is={tone}>{badge[language]}</State>
                </>
              )
              return <li key={id}>{test ? <Link to={path(test.href)}>{line}</Link> : <span>{line}</span>}</li>
            })}
          </ul>
        </div>
      )}
      <p className="lp-small">{t(`Of ${counts.all} calls:`, `Das ${counts.all} chamadas:`)}</p>
      <ul className="lp-counts">
        {saidOf(counts).map((standing) => (
          <li key={standing}>
            <Dot tone={COUNTED[standing].tone} />
            <b>{counts[standing]}</b> {countWords(standing, counts[standing])[language]}
            {standing === 'on' && counts.next ? <small> ({nextSaid(language, counts.next)})</small> : null}
          </li>
        ))}
      </ul>
      <p className="lp-doors">
        <Button main href={path(PROGRAM_PAGE)}>
          <ProgramMark />
          {USE[language]}
        </Button>
      </p>
    </section>
  )
}
