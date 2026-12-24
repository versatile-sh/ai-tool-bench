import { answerOfSide } from '../../app/components/score/data.server.ts'
import { headlineOf, isSmall, sentence, sentenceOf } from '../../app/components/score/words.ts'
import { COUNTED } from '../data/answers.ts'
import { labelOf } from '../data/labels.ts'
import { isSmallLoss, shareLost } from '../data/loss.ts'
import type { Comparison, Verdict } from '../data/model.ts'
import { IDLE } from '../data/notes.ts'
import { typed } from '../data/proofs.ts'
import { report } from '../data/report.server.ts'
import type { Answer } from '../data/scorecard.ts'
import type { Words } from '../data/status.ts'
import { int } from '../format.ts'
import { TASKS } from '../i18n/asked.ts'
import type { LanguageId } from '../languages.ts'
import { absent, both, type Absent } from './say.ts'
import { modelOf } from './summary.server.ts'
import { factsOf, NO_FACTS, oneByOne, tenth, valuesOf } from './sums.ts'
import type { Known } from './test.server.ts'

/** A way to the same without the tool, and what it did on the same examples, all of them added up. */
export type Simpler = {
  side: string
  name: Words
  command?: string
  measure: string
  change_pct: number
  examples_less: number
  examples_same: number
  examples_more: number
  facts: { kept: number; of: number; lost_pct: number } | Absent
  verdict: Verdict | Absent
  sentence: Words
}

const NONE = absent(
  'This test has no simpler way to compare with.',
  'Este teste não tem um jeito mais simples para comparar.',
)

const NO_VERDICT = absent(
  'The test compares this way only with the tool, so its own change has no verdict.',
  'O teste só compara este jeito com a ferramenta, então a mudança dele não tem veredito próprio.',
)

const sum = (values: number[]): number => values.reduce((total, value) => total + value, 0)

type Counts = {
  less: number
  same: number
  more: number
  examples: number
  kept: number
  wanted: number
}

type Say = (language: LanguageId) => string

/** In how many examples it went the way of the total, and how many facts are still there, said after the total. */
function countsOf(language: LanguageId, change: number, counts: Counts, names: string): string {
  const { less, same, more, examples, kept, wanted } = counts
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const of = (some: number, all: number): string =>
    `${int(language, some)} ${t('of', 'de')} ${int(language, all)}`
  const often =
    change === 0
      ? t(`The same in ${of(same, examples)} examples`, `Igual em ${of(same, examples)} exemplos`)
      : change < 0
        ? t(`Shorter in ${of(less, examples)} examples`, `Menor em ${of(less, examples)} exemplos`)
        : t(`Longer in ${of(more, examples)} examples`, `Maior em ${of(more, examples)} exemplos`)
  const still = wanted > 0 && t(`${of(kept, wanted)} ${names} kept`, `${of(kept, wanted)} ${names} mantidos`)
  return `${[often, still].filter(Boolean).join(', ')}.`
}

/** What the test looks for, such as names or titles and links. */
const namesOf = (test: string, language: LanguageId): string =>
  TASKS[test]?.kept[language] ?? (language === 'en' ? 'facts' : 'fatos')

type Way = { change: number; loss: number; verdict?: Verdict; pair?: Comparison }

/** What a way does to a text, in the sentence that a tool gets for the same. */
function ofText({ meta }: Known, { change, loss, verdict }: Way, counts: Counts): Say {
  const proven = verdict !== 'not proven'
  const lost = loss > 0
  const answer: Answer = {
    main: 'read',
    change,
    proven,
    failed: false,
    lost,
    loss,
    ...(lost && { doubt: true }),
    ...(!isSmallLoss(loss) && { spoiled: true }),
  }
  return (language) =>
    [
      isSmall(answer) && `${headlineOf(answer)[language]}.`,
      sentence(sentenceOf(language, answer, namesOf(meta.id, language))),
      countsOf(language, change, counts, namesOf(meta.id, language)),
    ]
      .filter(Boolean)
      .join(' ')
}

/** What a way does to a whole job: its price, how often it is cheaper and how many jobs come out right. */
function ofJobs({ meta }: Known, { change, pair }: Way, arm: string, { less, more, examples }: Counts): Say {
  const answer = answerOfSide(meta, arm)
  const [check] = pair?.outcomes ?? []
  return (language) => {
    const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
    const of = (some: number, all: number): string =>
      `${int(language, some)} ${t('of', 'de')} ${int(language, all)}`
    const [without, own] = [check?.reference, check?.candidate].map((side) =>
      side && side.total > 0 ? of(side.passed, side.total) : undefined,
    )
    const counted = COUNTED[check?.name ?? '']?.[language] ?? check?.name
    return [
      answer && sentence(sentenceOf(language, answer, namesOf(meta.id, language))),
      change < 0
        ? t(`Cheaper in ${of(less, examples)} jobs.`, `Mais barata em ${of(less, examples)} tarefas.`)
        : t(`More expensive in ${of(more, examples)} jobs.`, `Mais cara em ${of(more, examples)} tarefas.`),
      own &&
        without &&
        t(
          `${own} ${counted}, against ${without} with nothing added.`,
          `${own} ${counted}, contra ${without} sem nada a mais.`,
        ),
    ]
      .filter(Boolean)
      .join(' ')
  }
}

function simplerOf(known: Known, base: string, measure: string, arm: string): Simpler[] {
  const { suite, entry, meta } = known
  const values = valuesOf(entry.items, measure, arm, base)
  const before = sum(values.map(([without]) => without))
  if (before <= 0) return []
  const change = 100 * (sum(values.map(([, own]) => own)) / before - 1)
  const pair = entry.comparisons.find((comparison) => comparison.arm === arm && comparison.against === base)
  const verdict = pair?.metrics[measure]?.verdict
  const facts = entry.items.flatMap((item) => (item.facts ? [item.facts] : []))
  const wanted = sum(facts.map((fact) => fact.wanted))
  const keptBy = (side: string): number => sum(facts.map((fact) => fact.arms[side] ?? 0))
  const loss = shareLost({ value: keptBy(base), of: wanted }, { value: keptBy(arm), of: wanted })
  const { examples_less, examples_same, examples_more } = oneByOne(values)
  const counts = {
    less: examples_less,
    same: examples_same,
    more: examples_more,
    examples: values.length,
    kept: keptBy(arm),
    wanted,
  }
  const way: Way = { change, loss, verdict, pair }
  const said = modelOf(meta) ? ofJobs(known, way, arm, counts) : ofText(known, way, counts)
  const command = entry.items.map(({ commands }) => commands[arm]).find(Boolean)
  return [
    Object.assign(
      { side: arm, name: labelOf(suite, entry, arm) },
      command && { command: typed(command).command },
      {
        measure,
        change_pct: tenth(change),
        examples_less,
        examples_same,
        examples_more,
        facts: wanted > 0 ? factsOf({ kept: keptBy(arm), wanted }) : NO_FACTS,
        verdict: verdict ?? NO_VERDICT,
        sentence: both(said),
      },
    ),
  ]
}

/** What everybody can do without the tool, measured on the same examples; a side that does nothing is none. */
export function simplerWays(known: Known): Simpler[] | Absent {
  const { entry, meta } = known
  const measure = entry.metrics.find(({ yesNo }) => !yesNo)?.name
  if (!measure) return NONE
  const { base } = report(meta)
  const ways = entry.arms.flatMap(({ name, role }) =>
    role === 'control' && !IDLE.test(name) ? simplerOf(known, base.arm, measure, name) : [],
  )
  return ways.length > 0 ? ways : NONE
}
