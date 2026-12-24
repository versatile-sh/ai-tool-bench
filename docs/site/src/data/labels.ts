import type { LanguageId } from '../languages.ts'
import type { Suite } from '../suites.ts'
import type { Case } from './model.ts'

/** The name a person reads for a side, with its version when the pinned input says it. */
export function labelOf(suite: Suite, entry: Case, arm: string): Record<LanguageId, string> {
  const given = suite.labels[arm]
  if (given) return given
  const version = entry.inputs.find((input) => input.name === arm)?.url?.match(/\/v(\d+(?:\.\d+)+)\//)?.[1]
  const name = version ? `${arm}\u00a0${version}` : arm
  return { en: name, 'pt-br': name }
}

/** A list of counts by side, such as "no-tool 10, comby 7.", with the names that the site gives the sides. */
export function withSideNames(suite: Suite, sentence: string, language: LanguageId): string {
  return sentence.replace(/(?<![\w-])[a-z][\w-]*(?= \d+[,.)])/g, (arm) => {
    const name = suite.labels[arm]?.[language]
    return name ? name.replace(/^\p{Lu}(?=\p{Ll}| )/u, (first) => first.toLowerCase()) : arm
  })
}
