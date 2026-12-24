import type { LedgerSide } from '../../src/data/ledger.ts'
import { displayTool } from './bench.tsx'
import type { useLanguage } from './use-language.ts'

type Words = Pick<ReturnType<typeof useLanguage>, 't' | 'language'>
type Side = Pick<LedgerSide, 'arm' | 'label' | 'role'>

/** True for the side that stands for an agent with nothing added. */
export const isPlain = (side: Side): boolean => /^(no|without)\b/i.test(side.label.en)

/** The name of a side as a reader says it: without the tool, with the tool, or its own name. */
export function sideName(side: Side, tool: string, { t, language }: Words): string {
  const name = displayTool(tool)
  if (side.role === 'baseline' && isPlain(side)) return t(`Without ${name}`, `Sem ${name}`)
  const label = displayTool(side.label[language])
  return label === name ? t(`With ${name}`, `Com ${name}`) : label
}
