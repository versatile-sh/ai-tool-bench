import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { Dot, styleOf } from '../../kit/figures.tsx'
import { Phosphor } from '../../kit/phosphor.tsx'
import type { Tone } from '../../../src/data/tone.ts'
import { DOES } from '../select/words.ts'
import { share } from '../score/words.ts'
import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { useLanguage } from '../use-language.ts'
import type { LandingData, Made } from './data.server.ts'
import { BECAUSE, STEPS, USE, WHY } from './program-words.ts'

const MOST = 10

const TONES: Record<Made['standing'], Tone> = { on: 'good', asks: 'even', waits: 'even' }

/** The heights in pixels of a line for a pasted text, for the word over the commands and for one command. */
const [PASTE, CAPTION, ROW] = [66, 36, 36]

/** One line of the picture: its height, what stands on the left and, where it has a thread, how far it came. */
type Line = { id: string; size: number; standing?: Made['standing']; pasted?: true; body: ReactNode }

/**
 * What our own tool takes today, each a thread into one point: the texts that a person pastes, then the commands.
 * The commands that are off are a number.
 */
export function Ours({ ours, pasted }: { ours: LandingData['ours']; pasted: LandingData['pasted'] }) {
  const { language, t, path } = useLanguage()
  if (!ours) return null
  const { counts, made } = ours
  const shown = made.length > MOST ? made.slice(0, MOST - 1) : made
  const rest = made.length - shown.length
  const words: Record<Made['standing'], string> = {
    on: t('on', 'ligada'),
    asks: t('asks first', 'pergunta antes'),
    waits: t('waits', 'aguarda'),
  }
  const lines: Line[] = [
    ...pasted.map(({ id, name, standing, change }): Line => ({
      id,
      size: PASTE,
      standing,
      pasted: true,
      body: (
        <>
          <b>{name[language]}</b>
          <span data-tone="good">
            {t(`${share(language, change)} cheaper job`, `tarefa ${share(language, change)} mais barata`)}
          </span>
          <small data-tone={TONES[standing]}>
            {standing === 'on' ? words.on : t('asks first: loses some', 'pergunta antes: perde algo')}
          </small>
        </>
      ),
    })),
    ...(pasted.length > 0 && shown.length > 0
      ? [{ id: 'caption', size: CAPTION, body: <small>{t('commands', 'comandos')}</small> }]
      : []),
    ...shown.map(({ id, typed, to, standing }): Line => ({
      id,
      size: ROW,
      standing,
      body: (
        <>
          <code>{typed?.[language] ?? to[language]}</code>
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
  const many: [tone: Tone, count: number, label: string][] = [
    ['good', counts.on, counts.on === 1 ? t('on', 'ligada') : t('on', 'ligadas')],
    [
      'even',
      counts.asks,
      counts.asks === 1 ? t('asks first', 'pergunta antes') : t('ask first', 'perguntam antes'),
    ],
    [
      'even',
      counts.waits,
      counts.waits === 1
        ? t('waits for a last proof', 'aguarda uma última prova')
        : t('wait for a last proof', 'aguardam uma última prova'),
    ],
    ['none', counts.off, counts.off === 1 ? t('off', 'desligada') : t('off', 'desligadas')],
  ]
  return (
    <section className="lp-part lp-ours k-card" aria-labelledby="lp-ours">
      <h2 id="lp-ours" className="k-titled">
        {PROGRAM}
      </h2>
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
        <div className="lp-flow" style={styleOf({ '--height': `${height}px` })}>
          <ul>
            {lines.map(({ id, size, pasted: large, body }) => (
              <li key={id} data-pasted={large} style={styleOf({ '--row': `${size}px` })}>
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
      <p className="lp-small">{t(`Of ${counts.all} commands today:`, `Dos ${counts.all} comandos hoje:`)}</p>
      <ul className="lp-counts">
        {many.map(([tone, count, label]) => (
          <li key={label}>
            <Dot tone={tone} />
            <b>{count}</b> {label}
          </li>
        ))}
      </ul>
      <p className="lp-doors">
        <Link className="lp-door lp-primary" to={path(PROGRAM_PAGE)} viewTransition>
          {USE[language]}
        </Link>
      </p>
    </section>
  )
}
