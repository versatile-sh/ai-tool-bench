import { int } from '../format.ts'
import type { LanguageId } from '../languages.ts'
import { BRIEFS } from '../i18n/briefs.ts'
import { en } from '../i18n/en.ts'
import { pt } from '../i18n/pt.ts'
import { suites } from '../suites.ts'
import { judged, speaker } from './answers.server.ts'
import { FIRST_CHECK, sentenceOf } from './answers.ts'
import { groupOf, ledger } from './ledger.server.ts'
import { modelName } from './model-name.ts'
import type { Group, LedgerSide } from './ledger.ts'
import type { Case } from './model.ts'
import type { Words } from './status.ts'
import { caseOf } from './store.server.ts'
import { toolUseOf } from './tool-use.ts'
import { versionOf } from './version.ts'

/** The short words of one test, ready to show: `shows` is built from what was measured. */
export type TestWords = {
  id: string
  name: Words
  question: Words
  how: Words
  shows: Words
  open: Words
  /** What the check of quality counted, such as facts kept; absent when nothing was checked. */
  check?: Words
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

const ANSWERS: Words = { en: 'every answer', 'pt-br': 'cada resposta' }

const ANSWERS_AND_CHANGES: Words = {
  en: 'every answer and every change that passed',
  'pt-br': 'cada resposta e cada mudança que passou',
}

/** What the two readers read: the changes as well where a case shows apart what the program alone said about them. */
const readIn = ({ metrics }: Case): Words =>
  metrics.some(({ name }) => name === FIRST_CHECK) ? ANSWERS_AND_CHANGES : ANSWERS

const filled = (language: LanguageId, entry: Case, text: string): string => {
  const version = entry.publicWith ? undefined : versionOf(entry)
  const values: Record<string, string> = {
    n: int(language, entry.items.length),
    model: modelName(entry.harness.model ?? ''),
    read: readIn(entry)[language],
  }
  return text
    .replace(/ \{v\}/g, version ? ` ${version}` : '')
    .replace(/\{(\w+)\}/g, (_, name: string) => values[name] ?? '')
}

const shown = (entry: Case, group: Group, side: LedgerSide | undefined): Words => {
  if (!side) return { en: '', 'pt-br': '' }
  const reference = group.sides.find((other) => other.role === 'baseline')
  const { facts, caveat } = judged({ group, entry, side, reference })
  const sentence = sentenceOf(facts)
  return {
    en: [sentence.en, caveat?.en].filter(Boolean).join(' '),
    'pt-br': [sentence['pt-br'], caveat?.['pt-br']].filter(Boolean).join(' '),
  }
}

/** What stays open, with a tool that most sessions left alone said first. */
const openOf = (open: Words, hardly: Words | undefined): Words =>
  hardly ? { en: `${hardly.en} ${open.en}`, 'pt-br': `${hardly['pt-br']} ${open['pt-br']}` } : open

/** The words of one test by the id of its case; none while the case has no short words. */
export function briefFor(id: string, tool?: string): TestWords | undefined {
  const words = BRIEFS[id]
  if (!words) return undefined
  for (const suite of suites) {
    const entry = caseOf(suite, id, tool)
    if (!entry) continue
    const group =
      ledger(new URLSearchParams(), suite.id).groups.find(
        (candidate) => candidate.id === id && candidate.tool === entry.tool,
      ) ?? groupOf(suite, entry, 'pieces')
    const both = (text: Words): Words => ({
      en: filled('en', entry, text.en),
      'pt-br': filled('pt-br', entry, text['pt-br']),
    })
    const side = speaker(suite, group) ?? group.sides.find((other) => other.role !== 'baseline')
    const use = side && toolUseOf(suite.tools[entry.tool]?.name ?? entry.tool, side, true)
    const check = group.quality
    const label = check ? { en: en.ledger.measures[check], 'pt-br': pt.ledger.measures[check] } : undefined
    return {
      id,
      name: suite.evals[id] ?? { en: entry.title, 'pt-br': entry.title },
      question: both(words.question),
      how: both(words.how),
      shows: shown(entry, group, side),
      open: openOf(both(words.open), use?.hardly),
      check:
        label?.en && label['pt-br'] ? { en: capital(label.en), 'pt-br': capital(label['pt-br']) } : undefined,
    }
  }
  return undefined
}
