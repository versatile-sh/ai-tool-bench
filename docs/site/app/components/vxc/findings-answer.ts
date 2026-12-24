import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { findings, type Findings } from './data.server.ts'
import { builtOf, kindsOf } from './kinds.ts'
import { RIVAL } from './words.ts'

/** What the check of the findings answers, in the word and the sentence that every place shows. */
export type FindingsAnswer = { same: boolean; word: Words; sentence: Words }

const findingsSentence = (language: LanguageId, { rows }: Findings): string => {
  const { equal, all, findings: found, shared } = builtOf(rows)
  const [some, whole, both_] = [int(language, equal), int(language, all), int(language, shared)]
  const others = kindsOf(rows)
    .filter(({ end, broken }) => broken || end === 'nothing')
    .map((kind) => `${int(language, kind.rows.length)} ${kind.name[language]}.`)
  const first =
    language === 'en'
      ? `vxc and ${RIVAL} report the same in ${some} of ${whole} repositories that build: ${both_} of ${int(language, found)} findings are equal to the letter.`
      : `O vxc e o ${RIVAL} relatam o mesmo em ${some} de ${whole} repositórios que compilam: ${both_} de ${int(language, found)} avisos são iguais ao pé da letra.`
  return [first, ...others].join(' ')
}

/** The answer of the test that compares what both linters report, which claims no saving. */
export function findingsAnswer(test: string): FindingsAnswer | undefined {
  const found = test === 'vxc-findings' ? findings() : undefined
  if (!found) return undefined
  const { equal, all } = builtOf(found.rows)
  return {
    same: equal === all,
    word:
      equal === all
        ? { en: 'Same findings', 'pt-br': 'Mesmos avisos' }
        : { en: 'Not always the same findings', 'pt-br': 'Nem sempre os mesmos avisos' },
    sentence: { en: findingsSentence('en', found), 'pt-br': findingsSentence('pt-br', found) },
  }
}
