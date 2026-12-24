import { portugueseOf } from '../i18n/portuguese.ts'
import { en } from '../i18n/en.ts'
import { pt } from '../i18n/pt.ts'
import type { Suite } from '../suites.ts'
import { translatable } from './declared.ts'
import { MEASURES } from './measures.ts'
import type { Case, Declared } from './model.ts'

const named = (suite: Suite, inputs: string[], arm: string): boolean =>
  arm in suite.labels || suite.brands.includes(arm) || inputs.includes(arm)

const worded = (check: string): boolean => check in en.ledger.measures && check in pt.ledger.measures

/** The sides and measures of a case file that have no words yet, so a result is never hidden on arrival. */
export function unnamedOf(suite: Suite, declared: Declared): string[] {
  return [
    ...declared.arms
      .filter((arm) => !named(suite, Object.keys(declared.pins), arm))
      .map((arm) => `a display name for ${arm}`),
    ...declared.measures
      .filter(({ name, check }) => !(check ? worded(name) : name in MEASURES))
      .map(({ name, check }) => `words for the ${check ? 'check' : 'measure'} "${name}"`),
  ]
}

function sentences(entry: Case): string[] {
  const { board, concept, agent, model, tasks, runs, isolation, judge, quality, measuredBy } = entry.harness
  return [
    entry.title,
    entry.question,
    entry.limits,
    board,
    concept,
    agent,
    model,
    tasks,
    runs,
    isolation,
    judge,
    quality,
    measuredBy,
    ...entry.arms.map((arm) => arm.why),
    ...entry.comparisons.map((comparison) => comparison.thesis),
    ...entry.exhibits.map((exhibit) => exhibit.title),
    ...entry.metrics.flatMap((metric) => Object.values(metric.except ?? {})),
    ...new Set(entry.items.map((item) => item.note)),
  ].flatMap(translatable)
}

/** What a case still lacks before a reader may see it, so that raw names and untranslated text never reach a page. */
export function missingOf(suite: Suite, entry: Case): string[] {
  const measures = entry.standings.flatMap((standing) => Object.keys(standing.quality))
  return [
    ...(entry.title === entry.id ? ['a title'] : []),
    ...(entry.harness.board ? [] : ['a board']),
    ...(entry.harness.quality ? [] : ['a meaning of quality']),
    ...(entry.id in suite.evals ? [] : ['a short name for the eval']),
    ...(entry.tool in suite.tools ? [] : [`a purpose for the tool ${entry.tool}`]),
    ...entry.arms
      .filter(
        (arm) =>
          !named(
            suite,
            entry.inputs.map((input) => input.name),
            arm.name,
          ),
      )
      .map((arm) => `a display name for ${arm.name}`),
    ...[...new Set(measures)].filter((name) => !worded(name)).map((name) => `words for the check "${name}"`),
    ...entry.metrics
      .filter((metric) => !metric.yesNo && !(metric.name in MEASURES))
      .map((metric) => `words for the measure "${metric.name}"`),
    ...sentences(entry)
      .filter((sentence) => !portugueseOf(sentence))
      .map((sentence) => `Portuguese for "${sentence}"`),
  ]
}
