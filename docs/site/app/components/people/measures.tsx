import type { ReactNode } from 'react'
import { MEASURES } from '../../../src/data/measures.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import { Segmented } from '../../figures/segmented.tsx'
import { State, type Tone } from '../../figures/state.tsx'
import { vars } from '../../kit/cx.ts'
import { useLanguage } from '../use-language.ts'
import type { Skill } from './data.server.ts'
import { changeOf, SIDES, TONES, type Measure, type OfSides, type Result, type SideId } from './result.ts'
import {
  changeWords,
  countWords,
  JOBS,
  NAMES,
  SHORT_NAMES,
  SIDE_NAMES,
  TESTED,
  valueOf,
} from './result-words.ts'

const WHOLE = 100

const nameOf = (metric: string): Words =>
  NAMES[metric] ?? MEASURES[metric]?.name ?? { en: metric, 'pt-br': metric }

type Side = { share: number; value: string; change?: string; tone: Tone }

/** One measure as it is shown: its three sides on one scale. */
type Shown = {
  id: string
  name: string
  short: string
  note?: string
  /** A share has an end, so its bars show how much of the whole is empty. */
  ends: boolean
  sides: OfSides<Side>
}

const ofSides = <T,>(make: (side: SideId) => T): OfSides<T> => ({
  alone: make('alone'),
  sentence: make('sentence'),
  skill: make('skill'),
})

/** What the colour of a proven difference says, for readers who do not see it. */
const SAID: Partial<Record<Tone, Words>> = {
  good: { en: 'better', 'pt-br': 'melhor' },
  bad: { en: 'worse', 'pt-br': 'pior' },
}

const Unseen = ({ children }: { children: ReactNode }) => <span className="p-hidden">{children}</span>

function Bars({ of: { name, note, ends, sides }, command }: { of: Shown; command: string }) {
  const { t, language } = useLanguage()
  const more: OfSides<ReactNode> = {
    alone: t('only the request', 'só o pedido'),
    sentence: t('added to the request', 'junto com o pedido'),
    skill: <code>/{command}</code>,
  }
  return (
    <div className="sk-measure" data-ends={ends || undefined}>
      <h3>{name}</h3>
      {note && <p>{note}</p>}
      <dl>
        {SIDES.map((side) => {
          const { share, value, change, tone } = sides[side]
          return (
            <div key={side} data-side={side} data-tone={side === 'alone' ? undefined : tone}>
              <dt>
                <b>{SIDE_NAMES[side][language]}</b>
                <Unseen>, </Unseen>
                <small>{more[side]}</small>
              </dt>
              <dd>
                <span className="sk-bar" style={vars({ '--share': share })} aria-hidden="true">
                  <i />
                </span>
                <b>{value}</b>
                {change && <Unseen>, </Unseen>}
                {change && (
                  <State is={tone}>
                    {change}
                    {tone in SAID && <Unseen>, {SAID[tone]?.[language]}</Unseen>}
                  </State>
                )}
              </dd>
            </div>
          )
        })}
      </dl>
    </div>
  )
}

/** Claude alone, one plain sentence and the skill in one measure at a time. The choice alone shows its bars, so it works without a script. */
export function Measured({ skill, result }: { skill: Skill; result: Result }) {
  const { t, language } = useLanguage()
  const { measures, right, findings, loaded, sessions } = result
  const words = TESTED[skill.name]
  const { many, made = many } = words?.jobs ?? JOBS
  const toneFor = (measure: Measure, side: SideId): Tone => {
    if (measure.decides && side !== 'alone') return TONES[findings[side]]
    return measure.tones[side] ?? 'even'
  }
  const shown = measures.map((measure): Shown => {
    const { metric, kind, values, decides } = measure
    const most = kind === 'share' ? WHOLE : Math.max(...Object.values(values))
    const name = nameOf(metric)[language]
    return {
      id: metric,
      name,
      short: SHORT_NAMES[metric]?.[language] ?? name,
      note: ((decides && words?.about) || MEASURES[metric]?.about)?.[language],
      ends: kind === 'share',
      sides: ofSides((side) => {
        const change = side === 'alone' ? undefined : changeOf(measure, side)
        return {
          share: values[side] / most,
          value: valueOf(language, kind, values[side]),
          change: change === undefined ? undefined : changeWords(language, kind, change),
          tone: toneFor(measure, side),
        }
      }),
    }
  })
  const answers: Shown | undefined = right && {
    id: 'right',
    name: t('Right answers', 'Respostas certas'),
    short: t('Right', 'Certos'),
    note: words?.right?.[language],
    ends: true,
    sides: ofSides((side) => {
      const { passed, total } = right.sides[side]
      const less = passed - right.sides.alone.passed
      return {
        share: passed / total,
        value: countWords(language, { right: passed, of: total }),
        change:
          side === 'alone'
            ? undefined
            : less === 0
              ? t('the same', 'igual')
              : `${int(language, Math.abs(less))} ${less > 0 ? t('more', 'a mais') : t('fewer', 'a menos')}`,
        tone: right.tones[side] ?? 'even',
      }
    }),
  }
  const [main, ...others] = shown
  const all = [main, answers, ...others].flatMap((one) => one ?? [])
  return (
    <>
      <Segmented
        name="sk-measure"
        legend={t('What we measured', 'O que medimos')}
        options={all.map(({ id, short }) => ({ value: id, label: short }))}
      />
      <div className="sk-measures">
        {all.map((one) => (
          <Bars key={one.id} of={one} command={skill.name} />
        ))}
      </div>
      <p className="sk-note">
        {t(
          `Average of ${int(language, sessions / SIDES.length)} ${made.en}. A change in percent is the one of a typical case. Green and red are proven, yellow is no clear difference.`,
          `Média de ${int(language, sessions / SIDES.length)} ${made['pt-br']}. A mudança em % é a de um caso típico. Verde e vermelho têm prova, amarelo é sem diferença clara.`,
        )}
        {loaded &&
          t(
            ` The skill was read in ${int(language, loaded.used)} of ${int(language, loaded.of)} runs.`,
            ` A skill foi lida em ${int(language, loaded.used)} de ${int(language, loaded.of)} vezes.`,
          )}
      </p>
    </>
  )
}
