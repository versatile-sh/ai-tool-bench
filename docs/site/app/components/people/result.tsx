import type { ReactNode } from 'react'
import { Link } from 'react-router'
import { decisionWords, firstPartWords } from '../../../src/data/first-part.ts'
import { MEASURES } from '../../../src/data/measures.ts'
import { portugueseOf } from '../../../src/i18n/portuguese.ts'
import { int } from '../../../src/format.ts'
import { modelName } from '../bench.tsx'
import { Badge, Bar, Bold, Fold, State, Words, type Tone } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { Person, Skill } from './data.server.ts'
import {
  changeOf,
  SIDES,
  TONES,
  type Failure,
  type Finding,
  type Measure,
  type Result,
  type SideId,
} from './result.ts'
import {
  changeWords,
  countWords,
  jobName,
  JOBS,
  lostOf,
  NAMES,
  SIDE_NAMES,
  TESTED,
  valueOf,
  verdictOf,
} from './result-words.ts'
import { TestFacts } from './skill.tsx'
import type { Text } from './texts.server.ts'
import { opening, TextList } from './texts.tsx'
import { told } from './words.ts'

/** From this share on, in the good direction, a side has almost nothing left to win. */
const NEARLY = 90

const lower = (text: string): string => text.charAt(0).toLowerCase() + text.slice(1)

const nameOf = (metric: string): { en: string; 'pt-br': string } =>
  NAMES[metric] ?? MEASURES[metric]?.name ?? { en: metric, 'pt-br': metric }

/** What the number that decides says, in one sentence without its verdict. */
function Said({
  finding,
  main,
  skill,
  first,
}: {
  finding: Finding
  main: Measure
  skill: Skill
  first: boolean
}) {
  const { t, language } = useLanguage()
  const words = TESTED[skill.name]
  if (finding === 'open')
    return first
      ? t('no clear difference so far.', 'até aqui, nenhuma diferença clara.')
      : t('no clear difference.', 'nenhuma diferença clara.')
  if (finding === 'same') return t('it is the same with the skill.', 'com a skill fica igual.')
  const [without, own] = [main.values.alone, main.values.skill].map((value) =>
    valueOf(language, main.kind, value),
  )
  return (
    <>
      <Words is={TONES[finding]}>{own}</Words>{' '}
      {words ? words.share[language] : lower(nameOf(main.metric)[language])}
      {t(', instead of ', ', em vez de ')}
      <b>{without}</b>.
    </>
  )
}

/** What the skill got wrong more often than Claude alone, as a fact of single jobs and not as a verdict. */
function Lost({ skill, page, of }: { skill: Skill; page: string; of: Failure }) {
  const { t, language } = useLanguage()
  const { one, many, none } = TESTED[skill.name]?.jobs ?? JOBS
  const words = lostOf(of.check)
  const worst = <Link to={opening(page, of.worst)}>{lower(jobName(skill.name, of.worst)[language])}</Link>
  if (of.skill === 1)
    return (
      <p>
        {t('With the skill, ', 'Com a skill, ')}
        {one[language]} <Words is="bad">{words.one[language]}</Words>: {worst}.{' '}
        {t(`Without it, ${none.en}.`, `Sem ela, ${none['pt-br']}.`)}
      </p>
    )
  const without = of.alone > 0 ? int(language, of.alone) : none[language]
  return (
    <p>
      {t('With the skill, ', 'Com a skill, ')}
      <b>{countWords(language, { right: of.skill, of: of.of })}</b> {many[language]}{' '}
      <Words is="bad">{words.many[language]}</Words>
      {t('; without it, ', '; sem ela, ')}
      <b>{without}</b>
      {t('. The worst: ', '. O pior caso: ')}
      {worst}.
    </p>
  )
}

/** What one plain sentence does instead of the skill. */
function Instead({ finding, sentence }: { finding: Finding; sentence: string }) {
  const { t } = useLanguage()
  const quote = <q lang="en">{sentence}</q>
  if (finding === 'better')
    return (
      <p>
        {t('The skill does better than the plain sentence ', 'A skill vai melhor que a frase simples ')}
        {quote}
      </p>
    )
  return (
    <p>
      {t('The plain sentence ', 'A frase simples ')}
      {quote}{' '}
      {finding === 'worse'
        ? t('does better than the skill.', 'vai melhor que a skill.')
        : t('in place of the skill: no clear difference.', 'no lugar da skill: nenhuma diferença clara.')}
    </p>
  )
}

/** The answer first: the verdict, what it rests on, and what went wrong. */
function Answer({
  skill,
  page,
  result,
  main,
}: {
  skill: Skill
  page: string
  result: Result
  main: Measure
}) {
  const { t, language } = useLanguage()
  const { first, findings, failures, wins, losses, promise } = result
  const finding = findings.skill
  const words = TESTED[skill.name]
  const { many } = words?.jobs ?? JOBS
  const done = main.better === 'lower' ? 100 - main.values.alone : main.values.alone
  return (
    <div className="sk-answer">
      <p className="sk-verdict">
        <span>
          <State is={TONES[finding]}>{verdictOf(finding, first !== undefined)[language]}</State>:{' '}
          <Said finding={finding} main={main} skill={skill} first={first !== undefined} />
        </span>
        {first && <Badge>{(finding === 'open' ? decisionWords : firstPartWords)(language, first)}</Badge>}
      </p>
      {finding === 'open' && !first && promise && (
        <p>
          <Bold>
            {t(
              `Better in ${wins} of ${promise.of} ${many.en}, worse in ${losses}. Before the first session we promised to call it proven only from ${promise.wins} of ${promise.of}.`,
              `Melhor em ${wins} de ${promise.of} ${many['pt-br']}, pior em ${losses}. Antes da primeira sessão prometemos só dizer que está comprovado a partir de ${promise.wins} de ${promise.of}.`,
            )}
          </Bold>
        </p>
      )}
      {words && done >= NEARLY && (
        <p>
          <Bold>{words.room[language].replace('{n}', int(language, done))}</Bold>
        </p>
      )}
      {skill.sentence && <Instead finding={findings.versus} sentence={skill.sentence} />}
      {failures.map((failure) => (
        <Lost key={failure.check} skill={skill} page={page} of={failure} />
      ))}
    </div>
  )
}

function Head({
  side,
  skill,
  finding,
  first,
}: {
  side: SideId
  skill: Skill
  finding?: Finding
  first: boolean
}) {
  const { t, language } = useLanguage()
  return (
    <th scope="col" data-side={side}>
      <b>{SIDE_NAMES[side][language]}</b>
      {side === 'alone' && <span>{t('only the request', 'só o pedido')}</span>}
      {side === 'sentence' && <span>{t('added to the request', 'junto com o pedido')}</span>}
      {side === 'skill' && ' '}
      {side === 'skill' && <code>/{skill.name}</code>}
      {finding && finding !== 'open' && (
        <State is={TONES[finding]}>{verdictOf(finding, first)[language]}</State>
      )}
    </th>
  )
}

function Row({
  label,
  note,
  decides,
  children,
}: {
  label: string
  note?: string
  decides?: boolean
  children: ReactNode
}) {
  return (
    <tr data-decides={decides || undefined}>
      <th scope="row">
        {label}
        {note && <small>{note}</small>}
      </th>
      {children}
    </tr>
  )
}

/** What the colour of a value says, for who cannot see it. */
function Unseen({ tone }: { tone?: Tone }) {
  const { t } = useLanguage()
  if (tone === 'good') return <i>{t(' better', ' melhor')}</i>
  return tone === 'bad' ? <i>{t(' worse', ' pior')}</i> : null
}

/** The same as a word on the colour, where no other word stands beside the number. */
function Seen({ tone }: { tone?: Tone }) {
  const { t } = useLanguage()
  if (tone === 'good') return <small>{t('better', 'melhor')}</small>
  return tone === 'bad' ? <small>{t('worse', 'pior')}</small> : null
}

/** The bar of one side: the side without the skill in a light tint of what the skill reached. */
const toneOf = (side: SideId, findings: Result['findings']): Tone =>
  TONES[side === 'sentence' ? findings.sentence : findings.skill]

function Values({ measure, findings }: { measure: Measure; findings: Result['findings'] }) {
  const { language } = useLanguage()
  const { kind, values, tones, decides } = measure
  return SIDES.map((side) => {
    const change = side === 'alone' ? undefined : changeOf(measure, side)
    return (
      <td key={side} data-side={side} data-tone={tones[side]}>
        <span className="sk-value">
          <b>{valueOf(language, kind, values[side])}</b>
          {change !== undefined && <small>{changeWords(language, kind, change)}</small>}
          <Unseen tone={tones[side]} />
        </span>
        {decides && <Bar share={values[side]} is={toneOf(side, findings)} />}
      </td>
    )
  })
}

/** Claude alone, one plain sentence and the skill, side by side in every measure that a reader asks for. */
function Compared({ skill, result }: { skill: Skill; result: Result }) {
  const { t, language } = useLanguage()
  const { measures, right, findings, first, loaded } = result
  const [main, second, ...others] = measures
  const words = TESTED[skill.name]
  const coloured = [...measures.map(({ tones }) => tones), right?.tones ?? {}].some(
    (tones) => Object.keys(tones).length > 0,
  )
  return (
    <section className="sk-compared">
      <table>
        <thead>
          <tr>
            <td>
              {t(
                `Average of ${int(language, result.sessions / SIDES.length)} ${(words?.jobs ?? JOBS).many.en}`,
                `Média de ${int(language, result.sessions / SIDES.length)} ${(words?.jobs ?? JOBS).many['pt-br']}`,
              )}
              <small>
                {coloured
                  ? t('Only green and red are proven.', 'Só verde e vermelho têm prova.')
                  : t('Any difference may be chance.', 'A diferença pode ser acaso.')}
              </small>
            </td>
            {SIDES.map((side) => (
              <Head
                key={side}
                side={side}
                skill={skill}
                finding={side === 'alone' ? undefined : findings[side]}
                first={first !== undefined}
              />
            ))}
          </tr>
        </thead>
        <tbody>
          {main && (
            <Row label={nameOf(main.metric)[language]} note={words?.about?.[language]} decides>
              <Values measure={main} findings={findings} />
            </Row>
          )}
          {right && (
            <Row label={t('Right', 'Certos')} note={words?.right?.[language]}>
              {SIDES.map((side) => {
                const { passed, total } = right.sides[side]
                return (
                  <td key={side} data-side={side} data-tone={right.tones[side]}>
                    <span className="sk-value">
                      <b>{countWords(language, { right: passed, of: total })}</b>
                      <Seen tone={right.tones[side]} />
                    </span>
                  </td>
                )
              })}
            </Row>
          )}
          {[...(second ? [second] : []), ...others].map((measure) => (
            <Row key={measure.metric} label={nameOf(measure.metric)[language]}>
              <Values measure={measure} findings={findings} />
            </Row>
          ))}
        </tbody>
      </table>
      {loaded && (
        <p className="sk-note">
          {t(
            `The skill was read in ${int(language, loaded.used)} of ${int(language, loaded.of)} runs.`,
            `A skill foi lida em ${int(language, loaded.used)} de ${int(language, loaded.of)} vezes.`,
          )}
        </p>
      )}
    </section>
  )
}

/** The test itself behind one click: what was asked, how it was judged, and what it cannot say. */
function Test({ skill, result }: { skill: Skill; result: Result }) {
  const { t, language } = useLanguage()
  const { limits, links, sessions, model } = result
  const text = limits && language !== 'en' ? (portugueseOf(limits) ?? limits) : limits
  return (
    <Fold
      title={t('The whole test', 'O teste inteiro')}
      note={t(
        'what we asked, who judges, what it cannot say',
        'o que pedimos, quem julga e o que ele não diz',
      )}
    >
      <TestFacts
        skill={skill}
        more={[
          [t('Runs', 'Sessões'), `${int(language, sessions)}, ${modelName(model ?? '', t)}`],
          ...(text ? [[t('Limits', 'Limites'), text] satisfies [string, string]] : []),
          [
            t('Proof', 'Prova'),
            <span key="proof" className="sk-links">
              <a href={links.record}>{t('Every number', 'Todos os números')}</a>
              <a href={links.test}>{t('How to repeat it', 'Como repetir')}</a>
            </span>,
          ],
        ]}
      />
    </Fold>
  )
}

/** The page of a skill whose test has a result. */
export function TestedSkill({
  person,
  skill,
  result,
  texts,
}: {
  person: Person
  skill: Skill
  result: Result
  texts: Text[]
}) {
  const { t, language, path } = useLanguage()
  const page = path(`/skills/${person.id}/${skill.name}`)
  const main = result.measures.find(({ decides }) => decides)
  if (!main) return null
  return (
    <article className="sk-page">
      <section className="sk-result p-card k-card">
        <header className="sk-head">
          <h2 className="k-titled">{skill.name}</h2>
          <p>{told(language, skill.id, skill.promise, skill.counts).does}</p>
          <a href={person.url}>{t(`By ${person.short}`, `Por ${person.short}`)}</a>
        </header>
        <Answer skill={skill} page={page} result={result} main={main} />
        <Compared skill={skill} result={result} />
      </section>
      <TextList skill={skill.name} page={page} result={result} main={main} texts={texts} />
      <div className="p-card k-card">
        <Test skill={skill} result={result} />
      </div>
    </article>
  )
}
