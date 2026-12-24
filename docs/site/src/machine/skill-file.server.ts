import { searchOf } from '../../app/components/people/address.ts'
import { people, type Person, type Skill } from '../../app/components/people/data.server.ts'
import { planPt } from '../../app/components/people/plan.pt.ts'
import { jobName, lostOf, SIDE_NAMES, TESTED } from '../../app/components/people/result-words.ts'
import {
  changeOf,
  SIDES,
  type Job,
  type Measure,
  type MeasureKind,
  type OfSides,
  type Result,
  type SideId,
} from '../../app/components/people/result.ts'
import { armsOf, caseOfSkill } from '../../app/components/people/tested.server.ts'
import { NO_FAIR_TEST } from '../../app/components/people/untested.ts'
import { told } from '../../app/components/people/words.ts'
import { capital } from '../../app/components/score/words.ts'
import type { Case, Pass } from '../data/model.ts'
import { linkTo } from '../data/proof.server.ts'
import type { Words } from '../data/status.ts'
import type { Tone } from '../data/tone.ts'
import { workOf, type Folders } from '../data/work.server.ts'
import { portugueseOf } from '../i18n/portuguese.ts'
import { skillSuite } from '../suites.ts'
import { skillData } from './address.ts'
import { headOf } from './head.server.ts'
import { full, pagesOf } from './origin.ts'
import { readerOf } from './reader.ts'
import { absent, both } from './say.ts'
import { nameOf, skillFacts, skillTest } from './skill.server.ts'
import { NO_AI } from './summary.server.ts'
import { tenth } from './sums.ts'
import { NO_DATE, versionsOf } from './test.server.ts'

const NO_RESULT = absent(
  'No result yet. Each skill gets a job of its own, without and with the skill.',
  'Ainda não há resultado. Cada skill ganha uma tarefa só dela, sem e com a skill.',
)

/** What stands in the place of a result, or of the number that decides, when we know no fair test. */
const noFairTest = (id: string) => {
  const why = NO_FAIR_TEST[id]
  return why && absent(`We know no fair test. ${why.en}`, `Não conhecemos um teste justo. ${why['pt-br']}`)
}

const pageOf = (person: Person, { name }: Skill): string => `/skills/${person.id}/${name}`

/** What a list says about a skill: what it does, what decides, the answer once there is one, and where the rest is. */
function lineOf(person: Person, skill: Skill) {
  const test = skillTest(skill)
  const said = (field: 'does' | 'counts') =>
    both((language) => told(language, skill.id, skill.promise, skill.counts)[field])
  return {
    id: skill.id,
    name: skill.name,
    author: person.name,
    does: said('does'),
    project: person.url,
    decides: noFairTest(skill.id) ?? said('counts'),
    answer: test?.answer ?? noFairTest(skill.id) ?? NO_RESULT,
    tests: test ? [test.id] : [],
    pages: pagesOf(pageOf(person, skill)),
  }
}

/** Every skill on the plan, with the answer of its test once it has one. */
export const skillLines = () =>
  people().flatMap((person) =>
    person.skills.map((skill) => Object.assign(lineOf(person, skill), { data: full(skillData(skill.name)) })),
  )

const planned = (text: string): Words => ({ en: capital(text), 'pt-br': capital(planPt[text] ?? text) })

const planOf = ({ job, judge, second, unjudged, sentence }: Skill) =>
  Object.assign(
    { job: planned(job), judge: planned(judge), also_counted: planned(second) },
    unjudged && { not_judged: planned(unjudged) },
    sentence && { plain_sentence: sentence },
  )

const UNITS: Record<MeasureKind, string> = {
  share: 'per cent',
  price: 'dollars',
  time: 'ms',
  tokens: 'tokens',
  count: 'count',
}

/** Whether a side is proven to do better than Claude alone, by the colour that its number has on the page. */
const judgedBy = (tone: Tone | undefined, same: boolean): string =>
  tone === 'good' ? 'better' : tone === 'bad' ? 'worse' : same ? 'same' : 'may-be-chance'

const rounded = (value: number): number => Number(value.toFixed(4))

function valueOn(measure: Measure, side: SideId) {
  const change = side === 'alone' ? undefined : changeOf(measure, side)
  const moved = change !== undefined && {
    [measure.kind === 'share' ? 'change_points' : 'change_pct']: tenth(change),
    judged: judgedBy(measure.tones[side], Math.abs(change) < 0.05),
  }
  return Object.assign({ side, value: rounded(measure.values[side]) }, moved)
}

const triesOf = ({ passed, total }: Pick<Pass, 'passed' | 'total'>) => ({ passed, of: total })

const NOT_CHECKED = absent(
  'The result does not say how many jobs came out right.',
  'O resultado não diz quantas tarefas saíram certas.',
)

/** How often each side got a job right, and what right means for this skill. */
function rightOf(name: string, { right }: Result) {
  if (!right) return NOT_CHECKED
  const means = TESTED[name]?.right
  const all = right.sides.alone
  return Object.assign(means ? { means } : {}, {
    sides: SIDES.map((side) => {
      const own = right.sides[side]
      const same = own.passed * all.total === all.passed * own.total
      const judged = side !== 'alone' && { judged: judgedBy(right.tones[side], same) }
      return Object.assign({ side, right: triesOf(own) }, judged)
    }),
  })
}

type Setting = { name: string; page: string; arms: OfSides<string>; folders: Folders }

/** What one side did in one job, with the page that shows its text and the folder with everything it wrote. */
function sideOf({ page, arms, folders }: Setting, { id, counts, passed, values }: Job, side: SideId) {
  const [counted, right, work] = [counts[side], passed[side], folders[id]?.[arms[side]]]
  return {
    side,
    value: rounded(values[side]),
    ...(counted && { counted: { count: rounded(counted.right), of: rounded(counted.of) } }),
    ...(right && { right: triesOf(right) }),
    page: full(`${page}${searchOf({ job: id, side })}`),
    ...(work && { work }),
  }
}

function exampleOf(setting: Setting, job: Job) {
  const { id, asked, price, time } = job
  return {
    id,
    name: jobName(setting.name, id),
    ...(asked && { asked: asked.all }),
    sides: SIDES.map((side) => sideOf(setting, job, side)),
    ...(price !== undefined && { price_change_pct: tenth(price) }),
    ...(time !== undefined && { time_change_pct: tenth(time) }),
  }
}

const NO_LIMITS = absent('The case names no further limits.', 'O caso não cita outros limites.')

function measuredOf(skill: Skill, page: string, entry: Case, arms: OfSides<string>, result: Result) {
  const { limits, links, loaded, measures, promise } = result
  const work = workOf(skillSuite, entry)
  const setting = { name: skill.name, page, arms, folders: work?.folders ?? {} }
  const [, ...english] = skillFacts(readerOf('en'), skill, result)
  const [, ...portuguese] = skillFacts(readerOf('pt-br'), skill, result)
  return Object.assign(
    {
      test: result.id,
      details: english.map((en, index) => ({ en, 'pt-br': portuguese[index] ?? en })),
      version: versionsOf(entry),
      model: result.model ?? NO_AI,
      date: entry.harness.date ?? NO_DATE,
      sessions_count: result.sessions,
      examples_count: result.jobs.length,
      examples_better: result.wins,
      examples_worse: result.losses,
    },
    promise && { proven_only_from: { examples_better: promise.wins, of: promise.of } },
    loaded && { skill_read: { sessions: loaded.used, of: loaded.of } },
    {
      sides: SIDES.map((side) => ({ id: side, name: SIDE_NAMES[side] })),
      measures: measures.map((measure) => ({
        id: measure.metric,
        name: nameOf(measure.metric),
        unit: UNITS[measure.kind],
        better: measure.better,
        decides: measure.decides === true,
        sides: SIDES.map((side) => valueOn(measure, side)),
      })),
      right_answers: rightOf(skill.name, result),
      went_wrong: result.failures.map(({ check, skill: own, alone, of, worst }) => ({
        name: lostOf(check).short,
        with_the_skill: own,
        alone,
        of,
        worst: jobName(skill.name, worst),
      })),
      limits: limits ? { en: limits, 'pt-br': portugueseOf(limits) ?? limits } : NO_LIMITS,
      files: Object.assign(
        {
          result: linkTo(skillSuite, `${skillSuite.results}/${entry.id}.json`).url,
          report: links.record,
          how_to_repeat: links.test,
        },
        work?.record && { record: work.record.url },
      ),
      examples: result.jobs.map((job) => exampleOf(setting, job)),
    },
  )
}

/** One skill with the plan of its test and, once there is a result, everything that its page shows. */
export function skillFile(name: string) {
  const [found] = people().flatMap((person) =>
    person.skills.flatMap((skill) => (skill.name === name ? [{ person, skill }] : [])),
  )
  if (!found) return undefined
  const { person, skill } = found
  const [test, entry, unfair] = [skillTest(skill), caseOfSkill(name), noFairTest(skill.id)]
  const arms = entry && armsOf(entry)
  return Object.assign(headOf('skill'), lineOf(person, skill), {
    author_says: skill.promise,
    plan: unfair ?? planOf(skill),
    result:
      test && entry && arms
        ? measuredOf(skill, pageOf(person, skill), entry, arms, test.result)
        : (unfair ?? NO_RESULT),
  })
}
