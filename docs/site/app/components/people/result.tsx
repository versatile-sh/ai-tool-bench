import { Link } from 'react-router'
import { decisionWords, firstPartWords } from '../../../src/data/first-part.ts'
import { MEASURES } from '../../../src/data/measures.ts'
import { portugueseOf } from '../../../src/i18n/portuguese.ts'
import { int } from '../../../src/format.ts'
import { modelName } from '../bench.tsx'
import { Badge, Bold, Fold, State, Words } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { Person, Skill } from './data.server.ts'
import { Measured } from './measures.tsx'
import { changeOf, TONES, type Failure, type Finding, type Measure, type Result } from './result.ts'
import {
  changeWords,
  countWords,
  jobName,
  JOBS,
  lostOf,
  NAMES,
  TESTED,
  valueOf,
  verdictOf,
} from './result-words.ts'
import { TestFacts } from './skill.tsx'
import type { Text } from './texts.server.ts'
import { opening, TextNumbers, Texts } from './texts.tsx'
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
      ? t('No clear difference so far.', 'Até aqui, nenhuma diferença clara.')
      : t('No clear difference.', 'Nenhuma diferença clara.')
  if (finding === 'same') return t('It is the same with the skill.', 'Com a skill fica igual.')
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

/** What the skill does to the price, with its colour only where that is proven. */
function Price({ measures }: { measures: Measure[] }) {
  const { t, language } = useLanguage()
  const price = measures.find(({ kind }) => kind === 'price')
  const change = price && changeOf(price, 'skill')
  if (!price || change === undefined) return null
  const tone = price.tones.skill
  return (
    <State is={tone ?? 'even'}>
      {t('Price: ', 'Preço: ')}
      {changeWords(language, 'price', change)}
      {!tone && t(', not proven', ', não comprovado')}
    </State>
  )
}

/** The answer first, in a few words; what it rests on is behind a click, but a mistake of the skill never is. */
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
  const { first, findings, failures, wins, losses, promise, measures } = result
  const finding = findings.skill
  const words = TESTED[skill.name]
  const { many } = words?.jobs ?? JOBS
  const done = Math.floor(main.better === 'lower' ? 100 - main.values.alone : main.values.alone)
  const chip = done === 100 ? (words?.chip.whole ?? words?.chip.most) : words?.chip.most
  const proven = finding !== 'open' && finding !== 'same'
  const said = (
    <p>
      <Said finding={finding} main={main} skill={skill} first={first !== undefined} />
    </p>
  )
  return (
    <div className="sk-answer">
      <p className="sk-verdict">
        <State is={TONES[finding]}>{verdictOf(finding, first !== undefined)[language]}</State>
        {first && <Badge>{(finding === 'open' ? decisionWords : firstPartWords)(language, first)}</Badge>}
      </p>
      {proven && said}
      <p className="sk-chips">
        {chip && done >= NEARLY && <Badge>{chip[language].replace('{n}', int(language, done))}</Badge>}{' '}
        <Price measures={measures} />
      </p>
      {failures.map((failure) => (
        <Lost key={failure.check} skill={skill} page={page} of={failure} />
      ))}
      <Fold title={t('Why', 'Por quê')}>
        <div className="sk-why">
          {!proven && said}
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
        </div>
      </Fold>
    </div>
  )
}

/** The test itself: what was asked, how it was judged, and what it cannot say. */
function Test({ skill, result }: { skill: Skill; result: Result }) {
  const { t, language } = useLanguage()
  const { limits, links, sessions, model } = result
  const text = limits && language !== 'en' ? (portugueseOf(limits) ?? limits) : limits
  return (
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
  )
}

/** The page of a skill whose test has a result: the answer with a text to see it in, then every number. */
export function TestedSkill({
  person,
  skill,
  result,
  text,
}: {
  person: Person
  skill: Skill
  result: Result
  text?: Text
}) {
  const { t, language, path } = useLanguage()
  const page = path(`/skills/${person.id}/${skill.name}`)
  const main = result.measures.find(({ decides }) => decides)
  if (!main) return null
  const { many } = TESTED[skill.name]?.jobs ?? JOBS
  const count = int(language, result.jobs.length)
  return (
    <article className="sk-page">
      <section className="sk-result p-card k-card">
        <div className="sk-said">
          <header className="sk-head">
            <h2 className="k-titled">{skill.name}</h2>
            <p>{told(language, skill.id, skill.promise, skill.counts).does}</p>
            <a href={person.url}>{t(`By ${person.short}`, `Por ${person.short}`)}</a>
          </header>
          <Answer skill={skill} page={page} result={result} main={main} />
        </div>
        {text && <Texts skill={skill.name} page={page} result={result} main={main} text={text} />}
      </section>
      <section className="sk-measured p-card k-card">
        <Measured skill={skill} result={result} />
        <div className="sk-more">
          <Fold
            title={t(`The numbers of all ${count} ${many.en}`, `Todos os números: ${count} ${many['pt-br']}`)}
          >
            <TextNumbers skill={skill.name} jobs={result.jobs} main={main} />
          </Fold>
          <Fold title={t('The whole test', 'O teste inteiro')}>
            <Test skill={skill} result={result} />
          </Fold>
        </div>
      </section>
    </article>
  )
}
