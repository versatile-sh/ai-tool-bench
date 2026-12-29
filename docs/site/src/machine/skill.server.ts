import { small } from '../../app/components/best/words.ts'
import type { Skill } from '../../app/components/people/data.server.ts'
import {
  allRightWords,
  countWords,
  jobName,
  JOBS,
  lostOf,
  NAMES,
  ruledOutWords,
  TESTED,
  valueOf,
  wordOf,
} from '../../app/components/people/result-words.ts'
import { resultOf } from '../../app/components/people/result.server.ts'
import {
  allRight,
  SIDES,
  TONES,
  type Failure,
  type Finding,
  type Measure,
  type Result,
  type SideId,
} from '../../app/components/people/result.ts'
import { capital } from '../../app/components/score/words.ts'
import { decisionWords, firstPartWords } from '../data/first-part.ts'
import { MEASURES } from '../data/measures.ts'
import type { Words } from '../data/status.ts'
import type { Tone } from '../data/tone.ts'
import { int } from '../format.ts'
import { readerOf, type Reader } from './reader.ts'
import { both } from './say.ts'
import type { Verdict, VerdictId } from './verdict.server.ts'

/** What was found about a skill, by the names that the answers of the tools have. */
const IDS: Record<Finding, VerdictId> = {
  better: 'yes',
  caught: 'no',
  worse: 'no',
  same: 'almost-none',
  open: 'unproven',
}

/** What a measure of a skill is called on its page. */
export const nameOf = (metric: string): Words =>
  NAMES[metric] ?? MEASURES[metric]?.name ?? { en: metric, 'pt-br': metric }

/** What the number that decides says, in the words of the page of the skill. */
function saidOf({ language, say }: Reader, name: string, result: Result): string {
  const { findings, first, measures } = result
  const easy = allRight(result)
  const main = measures.find(({ decides }) => decides)
  if (findings.skill === 'open' || !main)
    return first
      ? say('No clear difference so far.', 'Até aqui, nenhuma diferença clara.')
      : [
          say('No clear difference.', 'Nenhuma diferença clara.'),
          main && !easy && ruledOutWords(language, main),
        ]
          .filter(Boolean)
          .join(' ')
  if (easy) return allRightWords(measures)[language]
  if (findings.skill === 'same') return say('It is the same with the skill.', 'Com a skill fica igual.')
  const [without, own] = [main.values.alone, main.values.skill].map((value) =>
    valueOf(language, main.kind, value),
  )
  const of = TESTED[name]?.share[language] ?? small(nameOf(main.metric)[language])
  return `${own} ${of}, ${say('instead of', 'em vez de')} ${without}.`
}

/** What the test of a skill answers, as its page gives it. */
export function skillAnswer(name: string, result: Result): Verdict {
  const { findings, first } = result
  const mark = findings.skill === 'open' ? decisionWords : firstPartWords
  return Object.assign(
    {
      id: IDS[findings.skill],
      tone: TONES[findings.skill],
      word: wordOf(result),
      sentence: both((language) =>
        [saidOf(readerOf(language), name, result), first && `${capital(mark(language, first))}.`]
          .filter(Boolean)
          .join(' '),
      ),
    },
    first && { first_part: first },
  )
}

/** The test of a skill with its answer; undefined while its page shows no result. */
export function skillTest({
  name,
}: Pick<Skill, 'name'>): { id: string; answer: Verdict; result: Result } | undefined {
  const result = resultOf(name)
  return result && { id: result.id, answer: skillAnswer(name, result), result }
}

const MARKS: Partial<Record<Tone, Words>> = {
  good: { en: 'better', 'pt-br': 'melhor' },
  bad: { en: 'worse', 'pt-br': 'pior' },
}

/** Every measure of the page: Claude alone, one plain sentence and the skill, with a word where it is no chance. */
function measuresLine({ language, say, of }: Reader, { measures, right }: Result): string {
  const rowOf = (name: string, tones: Measure['tones'], valueOn: (side: SideId) => string): string => {
    const each = SIDES.map((side) => {
      const mark = MARKS[tones[side] ?? 'none']
      return mark ? `${valueOn(side)} (${mark[language]})` : valueOn(side)
    })
    return `${name} ${each.join(' / ')}`
  }
  const rows = measures.map(({ metric, kind, values, tones }) =>
    rowOf(nameOf(metric)[language], tones, (side) => valueOf(language, kind, values[side])),
  )
  const checked =
    right &&
    rowOf(say('Right', 'Certos'), right.tones, (side) =>
      of(right.sides[side].passed, right.sides[side].total),
    )
  const name = say(
    'Measures, Claude alone / one plain sentence / the skill',
    'Medidas, só o Claude / uma frase simples / a skill',
  )
  const chance = say(
    'A difference without a word beside it may be chance.',
    'Uma diferença sem palavra ao lado pode ser acaso.',
  )
  return `${name}: ${rows.toSpliced(1, 0, ...(checked ? [checked] : [])).join('; ')}. ${chance}`
}

/** From this share on Claude alone leaves a skill almost nothing to do, as on the page. */
const NEARLY = 90

/** Why nothing is proven where we promised more than the engine asks for, and how little was left to win. */
function whyLines({ language, say }: Reader, name: string, result: Result): string[] {
  const { findings, first, measures, promise, wins, losses } = result
  const { room, jobs = JOBS } = TESTED[name] ?? {}
  const main = measures.find(({ decides }) => decides)
  const done = main && (main.better === 'lower' ? 100 - main.values.alone : main.values.alone)
  return [
    ...(findings.skill === 'open' && !first && promise
      ? [
          say(
            `Better in ${wins} of ${promise.of} ${jobs.many.en}, worse in ${losses}. Before the first session we promised to call it proven only from ${promise.wins} of ${promise.of}.`,
            `Melhor em ${wins} de ${promise.of} ${jobs.many['pt-br']}, pior em ${losses}. Antes da primeira sessão prometemos só dizer que está comprovado a partir de ${promise.wins} de ${promise.of}.`,
          ),
        ]
      : []),
    ...(room && done !== undefined && done >= NEARLY
      ? [room[language].replace('{n}', int(language, done))]
      : []),
  ]
}

const INSTEAD: Record<'better' | 'worse' | 'open', Words> = {
  better: {
    en: 'The skill does better than the plain sentence',
    'pt-br': 'A skill vai melhor que a frase simples',
  },
  worse: { en: 'does better than the skill', 'pt-br': 'vai melhor que a skill' },
  open: {
    en: 'in place of the skill: no clear difference',
    'pt-br': 'no lugar da skill: nenhuma diferença clara',
  },
}

/** What one plain sentence does instead of the skill. */
function insteadLine({ language, say }: Reader, finding: Finding, sentence: string): string {
  const quote = `“${sentence}”`
  if (finding === 'better') return `${INSTEAD.better[language]} ${quote}`
  return `${say('The plain sentence', 'A frase simples')} ${quote} ${INSTEAD[finding === 'worse' ? 'worse' : 'open'][language]}.`
}

/** What the skill got wrong more often than Claude alone. */
function lostLine(
  { language, say }: Reader,
  name: string,
  { check, skill, alone, of, worst }: Failure,
): string {
  const { one, many, none } = TESTED[name]?.jobs ?? JOBS
  const words = lostOf(check)
  const job = small(jobName(name, worst)[language])
  if (skill === 1)
    return `${say('With the skill,', 'Com a skill,')} ${one[language]} ${words.one[language]}: ${job}. ${say('Without it', 'Sem ela')}, ${none[language]}.`
  const without = alone > 0 ? int(language, alone) : none[language]
  return `${say('With the skill,', 'Com a skill,')} ${countWords(language, { right: skill, of })} ${many[language]} ${words.many[language]}; ${say('without it', 'sem ela')}, ${without}. ${say('The worst', 'O pior caso')}: ${job}.`
}

/** The rest of the page in lines: its measures, why nothing is proven, the plain sentence and what went wrong. */
export function skillFacts(
  reader: Reader,
  { name, sentence }: Pick<Skill, 'name' | 'sentence'>,
  result: Result,
): string[] {
  const easy = allRight(result)
  return [
    measuresLine(reader, result),
    ...(easy ? [] : whyLines(reader, name, result)),
    ...(sentence && !easy ? [insteadLine(reader, result.findings.versus, sentence)] : []),
    ...result.failures.map((failure) => lostLine(reader, name, failure)),
  ]
}
