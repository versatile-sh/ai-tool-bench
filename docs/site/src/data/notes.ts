import { portugueseOf } from '../i18n/portuguese.ts'
import type { Case } from './model.ts'
import type { Words } from './status.ts'

/** Why an eval has a side that does nothing, and why its reference is that side or no tool at all. */
export type Notes = { idle?: Words; reference?: Words }

/** A side that does nothing, which shows how far two equal sides drift apart. */
export const IDLE = /^do(es)?-nothing/
const PLAIN = 'no-tool'

const percent = (value: number, language: string): string =>
  `${Math.abs(value).toLocaleString(language, { maximumFractionDigits: 1 })}%`

type Drift = { change: number; proven: boolean }

/** How far the price with the side that does nothing was from no tool, and whether the test proved it. */
export function driftOf(entry: Case, idle: string): Drift | undefined {
  const found = entry.comparisons.find((c) => c.arm === idle && c.against === PLAIN)
  const { typicalChange: change, verdict } = found?.metrics['cost in dollars'] ?? {}
  return change === undefined
    ? undefined
    : { change, proven: verdict === 'worsens' || verdict === 'improves' }
}

const idleNote = ({ change, proven }: Drift): Words => {
  const lower = change < 0
  if (proven && !lower)
    return {
      en: `An add-on costs something even when it does nothing: here its text alone made a typical job ${percent(change, 'en')} more expensive than no tool. A tool has to win that back first.`,
      'pt-br': `Um complemento custa algo mesmo sem fazer nada: aqui só o texto dele deixou uma tarefa típica ${percent(change, 'pt-BR')} mais cara que sem ferramenta. A ferramenta precisa ganhar isso de volta primeiro.`,
    }
  return {
    en: `The side that does nothing shows how far two equal sides drift apart by themselves: here it was ${percent(change, 'en')} ${lower ? 'cheaper' : 'more expensive'} than no tool.`,
    'pt-br': `O lado que não faz nada mostra quanto o custo muda sem ferramenta nenhuma: aqui ele ficou ${percent(change, 'pt-BR')} ${lower ? 'menor' : 'maior'} só por estar ligado.`,
  }
}

/** The reason the case gives for its reference, from the result or else from the case file. */
function stated(entry: Case): Words | undefined {
  const why = [...entry.arms, ...(entry.declared?.sides ?? [])].find(
    (arm) => arm.role === 'baseline' && arm.why,
  )?.why
  return why ? { en: why, 'pt-br': portugueseOf(why) ?? why } : undefined
}

export function notesOf(entry: Case): Notes {
  const idle = entry.arms.find((arm) => IDLE.test(arm.name))
  const drift = idle && driftOf(entry, idle.name)
  return { idle: drift && idleNote(drift), reference: stated(entry) }
}
