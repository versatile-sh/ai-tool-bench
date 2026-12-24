import type { LanguageId } from '../languages.ts'
import { portugueseOf } from '../i18n/portuguese.ts'
import { MEASURED } from './declared.ts'
import type { Case } from './model.ts'

export type Words = Record<LanguageId, string>

/** A result is provisional when its case says so, or when the case changed after it was measured. */
export type Status = { provisional: boolean; reasons: Words[] }

const FIELDS: Record<(typeof MEASURED)[number], Words> = {
  tasks: { en: 'the list of jobs', 'pt-br': 'a lista de tarefas' },
  runs: { en: 'the number of runs', 'pt-br': 'o número de execuções' },
  judge: { en: 'the judge', 'pt-br': 'o juiz' },
  quality: { en: 'what counts as quality', 'pt-br': 'o que conta como qualidade' },
  isolation: { en: 'the setting of the run', 'pt-br': 'o ambiente da execução' },
  agent: { en: 'the agent', 'pt-br': 'o agente' },
  model: { en: 'the model', 'pt-br': 'o modelo' },
}

const SIDES: Words = {
  en: 'The case now compares other sides than this result did.',
  'pt-br': 'O caso agora compara lados diferentes dos deste resultado.',
}
const COUNT: Words = {
  en: 'The case now lists another number of items.',
  'pt-br': 'O caso agora lista outra quantidade de itens.',
}
const PINS: Words = {
  en: 'The case now pins other versions of what is tested.',
  'pt-br': 'O caso agora fixa outras versões do que é testado.',
}

const BEFORE_FULL_RUN: Words = {
  en: 'Measured before the full run. The numbers may still change.',
  'pt-br': 'Medido antes da rodada completa. Os números ainda podem mudar.',
}

const changed = (names: Words[]): Words => ({
  en: `The case changed after this result was measured: ${names.map((name) => name.en).join(', ')}.`,
  'pt-br': `O caso mudou depois que este resultado foi medido: ${names.map((name) => name['pt-br']).join(', ')}.`,
})

/** What the case file says now that the stored result was not measured with. */
function drift(entry: Case): Words[] {
  const now = entry.declared
  if (!now) return []
  const sides = entry.arms.map((arm) => arm.name)
  const repinned = Object.entries(now.pins).some(
    ([name, pin]) => entry.inputs.find((input) => input.name === name)?.pin !== pin,
  )
  const fields = MEASURED.filter((key) => now.harness[key] && now.harness[key] !== entry.harness[key])
  return [
    ...(now.arms.length > 0 && now.arms.toSorted().join() !== sides.toSorted().join() ? [SIDES] : []),
    ...(now.items && now.items !== entry.items.length ? [COUNT] : []),
    ...(repinned ? [PINS] : []),
    ...(fields.length > 0 ? [changed(fields.map((key) => FIELDS[key]))] : []),
  ]
}

export function statusOf(entry: Case): Status {
  const stated = entry.harness.provisional ?? entry.declared?.provisional
  const reasons = [
    ...(stated ? [{ en: stated, 'pt-br': portugueseOf(stated) ?? stated }] : []),
    ...(entry.fromCaseFile ? [BEFORE_FULL_RUN] : []),
    ...drift(entry),
  ]
  return { provisional: reasons.length > 0, reasons }
}
