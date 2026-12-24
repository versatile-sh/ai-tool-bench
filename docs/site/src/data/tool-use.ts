import { int } from '../format.ts'
import type { LedgerSide } from './ledger.ts'
import type { Words } from './status.ts'

/** How often the tool of a side was used, in words; `unused` marks a test that says nothing about the tool. */
export type ToolUse = { unused: boolean; words: Words; where?: string }

/** A tool that was installed and never used: its test is neither a win nor a loss. */
export const neverUsed = (side: Pick<LedgerSide, 'toolRuns'>): boolean => side.toolRuns?.used === 0

const NOT_COUNTED: Words = {
  en: 'Use of the tool not counted',
  'pt-br': 'Ninguém contou se a ferramenta foi usada',
}

/** Nothing for a test of pieces without a count: there the tool runs on every input. */
export function toolUseOf(
  tool: string,
  side: Pick<LedgerSide, 'toolRuns'>,
  wholeJobs: boolean,
): ToolUse | undefined {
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
