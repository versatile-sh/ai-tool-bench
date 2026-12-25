import { int } from '../format.ts'
import type { LedgerSide } from './ledger.ts'
import type { ToolRuns } from './model.ts'
import type { Words } from './status.ts'

/**
 * How often the tool of a side was used, in words; `unused` marks a test that says nothing about the tool, and
 * `hardly` says what it means that most sessions did without it.
 */
export type ToolUse = {
  unused: boolean
  words: Words
  where?: string
  hardly?: Words
  /** In how many of the sessions it was used, set where that was under half. */
  seen?: [used: number, of: number]
}

/** A tool that was installed and never used: its test is neither a win nor a loss. */
export const neverUsed = (side: Pick<LedgerSide, 'toolRuns'>): boolean => side.toolRuns?.used === 0

/** A tool that Claude had in every session and left alone in most of them. */
export const hardlyUsed = ({ used, of }: Pick<ToolRuns, 'used' | 'of'>): boolean => used > 0 && used * 2 < of

const NOT_COUNTED: Words = {
  en: 'Use of the tool not counted',
  'pt-br': 'Ninguém contou se a ferramenta foi usada',
}

const PASTED: Words = {
  en: 'The text was pasted into every session.',
  'pt-br': 'O texto foi colado em todas as sessões.',
}

const littleSaid = (tool: string, { used, of }: ToolRuns): Words => ({
  en: `Claude had ${tool} in ${int('en', of)} sessions and used it in ${int('en', used)}. All of them count, so this test says little about ${tool} itself.`,
  'pt-br': `O Claude tinha o ${tool} em ${int('pt-br', of)} sessões e usou em ${int('pt-br', used)}. Todas contam, então este teste diz pouco sobre o ${tool} em si.`,
})

/** Nothing for a test of pieces without a count: there the tool runs on every input. */
export function toolUseOf(
  tool: string,
  side: Pick<LedgerSide, 'toolRuns' | 'pasted'>,
  wholeJobs: boolean,
): ToolUse | undefined {
  if (side.pasted) return { unused: false, words: PASTED }
  const runs = side.toolRuns
  if (!runs) return wholeJobs ? { unused: false, words: NOT_COUNTED } : undefined
  const [used, of] = [runs.used, runs.of]
  const where = runs.where || undefined
  if (used === 0)
    return {
      unused: true,
      where,
      words: {
        en: `Installed, never used: ${tool} was not used in any of ${int('en', of)} runs. This test shows what installing it costs, and nothing about the tool.`,
        'pt-br': `Instalado, nunca usado: o agente não usou o ${tool} em nenhuma das ${int('pt-br', of)} execuções. Este teste mostra o custo de instalar, e nada sobre a ferramenta.`,
      },
    }
  if (used < of)
    return {
      unused: false,
      where,
      ...(hardlyUsed(runs) && {
        hardly: littleSaid(tool, runs),
        seen: [used, of] satisfies [number, number],
      }),
      words: {
        en: `${tool} was used in ${int('en', used)} of ${int('en', of)} runs. All of them are counted.`,
        'pt-br': `O ${tool} foi usado em ${int('pt-br', used)} de ${int('pt-br', of)} execuções. Todas entram na conta.`,
      },
    }
  return {
    unused: false,
    where,
    words: {
      en: `${tool} was used in all ${int('en', of)} runs.`,
      'pt-br': `O ${tool} foi usado em todas as ${int('pt-br', of)} execuções.`,
    },
  }
}
