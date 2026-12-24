import type { Recorded } from '../../../src/data/recorded.ts'
import { int } from '../../../src/format.ts'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'

/** Where the tests with Claude stand, written in the language of the page; an empty gap is not said. */
export function useClaude({ tools, sessions, missing, parts, tests }: Recorded) {
  const { t, language, tag } = useLanguage()
  const count = (value: number) => int(language, value)
  const toolsMissing =
    missing === 1
      ? t(
          '1 tool has no result from a test with Claude yet.',
          '1 ferramenta ainda não tem resultado de um teste com o Claude.',
        )
      : t(
          `${count(missing)} tools have no result from a test with Claude yet.`,
          `${count(missing)} ferramentas ainda não têm resultado de um teste com o Claude.`,
        )
  const firstParts =
    parts === 1
      ? t(
          `1 of ${count(tests)} tests with Claude is still a first part, so its numbers can move.`,
          `1 de ${count(tests)} testes com o Claude ainda é uma primeira parte, então os números podem mudar.`,
        )
      : t(
          `${count(parts)} of ${count(tests)} tests with Claude are still a first part, so their numbers can move.`,
          `${count(parts)} de ${count(tests)} testes com o Claude ainda são uma primeira parte, então os números podem mudar.`,
        )
  return {
    ran: tests > 0,
    names: new Intl.ListFormat(tag, { type: 'conjunction' }).format(tools.map(displayTool)),
    sessions: count(sessions),
    toolsMissing: missing > 0 ? toolsMissing : '',
    gaps: [missing > 0 ? toolsMissing : '', parts > 0 ? firstParts : ''].filter(Boolean).join(' '),
  }
}
