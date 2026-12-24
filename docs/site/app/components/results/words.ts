import { claimed, HELD_HERE, inMost } from '../../../src/data/answers.ts'
import { duel, shareDuel, type Duel } from '../../../src/data/duel.ts'
import { shareLost } from '../../../src/data/loss.ts'
import { TASKS } from '../../../src/i18n/asked.ts'
import type { Copy } from '../../../src/i18n/en.ts'
import type { State } from '../../../src/data/model.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { lossWords } from '../score/words.ts'
import { SHORT, SIMPLER, type MeasureId } from './kinds.ts'
import type { Entry, Origin, Reading } from './list.server.ts'

export type Speech = { language: LanguageId; tag: string; t: (en: string, pt: string) => string; copy: Copy }

/** What a lead needs of the language. */
export type Voice = Pick<Speech, 'language' | 't'>

/** The three words for every test of ours without a result. */
export const noResult = ({ t }: Pick<Speech, 't'>): string => t('No result yet', 'Ainda não há resultado')

/** A reading ready to show: which number is better, how far apart they are and how long the bars are. */
export type Pair = Duel & { share: [number, number] }

const WHOLE = 100

/** Both numbers of a reading, written with the same unit and the same decimals. */
export function pairOf(language: LanguageId, { metric, values, verdict }: Reading): Pair {
  if (!metric) {
    const said = verdict === 'worsens' ? 'worse' : verdict === 'improves' ? 'better' : undefined
    return { ...shareDuel(language, values, said), share: values }
  }
  const top = Math.max(...values)
  return {
    ...duel(language, { metric, better: 'lower' }, values, verdict),
    share: [(values[0] / top) * WHOLE, (values[1] / top) * WHOLE],
  }
}

const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

function fileLead({ readings, test }: Entry, { language, t }: Voice): string {
  const { text, facts } = readings
  if (!text || !facts) return t('Not measured yet.', 'Ainda sem medição.')
  const [without, own] = facts.values
  const share = shareLost({ value: without }, { value: own })
  const gone = lossWords(language, share, TASKS[test]?.kept[language] ?? t('facts', 'fatos'))
  if (text.verdict === 'improves')
    return gone.mild
      ? t(`Shorter, and ${gone.said}.`, `Texto menor, e ${gone.said}.`)
      : t(`Shorter, but ${gone.said}.`, `Texto menor, mas ${gone.said}.`)
  if (text.verdict === 'worsens') return t(`Longer, and ${gone.said}.`, `Texto maior, e ${gone.said}.`)
  return gone.mild
    ? t('No proven difference in size.', 'Sem diferença comprovada no tamanho.')
    : t(`May not be shorter, and ${gone.said}.`, `Talvez nem encurte, e ${gone.said}.`)
}

/** What a test of whole jobs found against the agent alone, in one plain sentence. */
export const LEADS: Record<State, Words> = {
  'saves-quality-held': {
    en: 'Cheaper, and the work held up.',
    'pt-br': 'Mais barato, e o trabalho se manteve.',
  },
  'saves-quality-lost': {
    en: 'Cheaper, but the work got worse.',
    'pt-br': 'Mais barato, mas o trabalho piorou.',
  },
  'saves-quality-not-proven': {
    en: 'Cheaper, but the work may be worse.',
    'pt-br': 'Mais barato, mas o trabalho pode ter piorado.',
  },
  'saves-quality-not-measured': {
    en: 'Cheaper, but nobody checked the work.',
    'pt-br': 'Mais barato, mas ninguém conferiu o trabalho.',
  },
  'saving-not-proven': { en: 'No proven saving.', 'pt-br': 'Nenhuma economia comprovada.' },
  'too-few-to-tell': { en: 'Too few jobs to tell.', 'pt-br': 'Poucas tarefas para saber.' },
  'no-change': { en: 'No difference.', 'pt-br': 'Nenhuma diferença.' },
  'costs-more': { en: 'The same work costs more.', 'pt-br': 'O mesmo trabalho sai mais caro.' },
  'no-data': { en: 'No data yet.', 'pt-br': 'Ainda sem dados.' },
  'no-saving-claimed': { en: 'No saving is claimed.', 'pt-br': 'Nenhuma economia é afirmada.' },
}

const stateAlone = ({ control, alone, state }: Entry): State => (control ? alone : state) ?? 'no-data'

/** What the main test found against the same jobs without the tool, in a few words. */
export function leadOf(entry: Entry, speech: Voice): string {
  const { language, t } = speech
  if (entry.unused)
    return t('This test says nothing about the tool.', 'Este teste não diz nada sobre a ferramenta.')
  if (entry.text) return fileLead(entry, speech)
  const state = stateAlone(entry)
  return state === 'saves-quality-held' && entry.onTheseJobs
    ? `${t('Cheaper', 'Mais barato')}${HELD_HERE[language]}.`
    : LEADS[state][language]
}

function simplerOf(entry: Entry, { copy, t, language }: Speech): string | undefined {
  const { control, state, text } = entry
  if (!control || !state) return undefined
  const other = SIMPLER[control.en]?.[language] ?? `“${control[language]}”`
  if (state === 'saving-not-proven')
    return t(`Not proven better than ${other}.`, `Não está provado que ganha de ${other}.`)
  const most = inMost(entry.unchanged)[language]
  if (state !== 'costs-more') {
    const words =
      state === 'saves-quality-held' && entry.onTheseJobs
        ? `${t('Saves', 'Economiza')}${HELD_HERE[language]}`
        : copy.states[state]
    const verdict = claimed(words, state, language, entry.unchanged)
    return t(`Against ${other}: ${verdict}.`, `Contra ${other}: ${verdict}.`)
  }
  if (text) return t(`${capital(other)} shortens more ${most}.`, `${capital(other)} encurta mais ${most}.`)
  return stateAlone(entry).startsWith('saves')
    ? t(`${capital(other)} costs even less ${most}.`, `${capital(other)} custa menos ainda ${most}.`)
    : t(`${capital(other)} costs less ${most}.`, `${capital(other)} custa menos ${most}.`)
}

function secondOf({ second }: Entry, { copy, t, language }: Speech): string | undefined {
  if (!second) return undefined
  const name = capital(copy.ledger.seconds[second.name] ?? copy.ledger.measures[second.name] ?? second.name)
  const [without, own] = shareDuel(language, second.values).texts
  return t(`${name}: ${without} without, ${own} with.`, `${name}: ${without} sem, ${own} com.`)
}

/** What else the test says about the tool: the simple option beside it, and a second check it did worse on. */
export const asideOf = (entry: Entry, speech: Speech): string[] =>
  entry.unused ? [] : [simplerOf(entry, speech), secondOf(entry, speech)].filter((line) => line !== undefined)

/** The verdict of a tool with everything beside it, built from the state that the data give it. */
export const verdictOf = (entry: Entry, speech: Speech): string =>
  [leadOf(entry, speech), ...asideOf(entry, speech)].join(' ')

/** How often the agent used the tool, said only when some runs went without it. */
export function useOf({ runs, idle, unused }: Entry, { language, tag, t }: Speech): string | undefined {
  const names = new Intl.ListFormat(tag, { type: 'conjunction' }).format(
    idle.map((name) => `“${name[language]}”`),
  )
  const of = int(language, runs?.of ?? 0)
  const used = int(language, runs?.used ?? 0)
  const here = unused
    ? t(`Installed, but never used in ${of} runs.`, `Instalada, mas nunca usada em ${of} execuções.`)
    : runs && t(`Used in ${used} of ${of} runs.`, `Usada em ${used} de ${of} execuções.`)
  const elsewhere = names && t(`Never used in ${names}.`, `Nunca usada em ${names}.`)
  return [here, elsewhere].filter(Boolean).join(' ') || undefined
}

/** One sentence that names the measures whose difference may be nothing but chance. */
export function chanceOf(
  pairs: Partial<Record<MeasureId, Pair>>,
  order: MeasureId[],
  { language, tag, t }: Speech,
): string | undefined {
  const apart = order.filter((measure) => pairs[measure]?.gap !== undefined)
  const open = apart.filter((measure) => pairs[measure]?.chance && !pairs[measure]?.unasked)
  if (open.length === 0) return undefined
  if (open.length === apart.length && open.length > 2)
    return t('All differences may be chance.', 'Todas as diferenças podem ser acaso.')
  const names = new Intl.ListFormat(tag, { type: 'conjunction' }).format(
    open.map((measure) => SHORT[measure][language].toLowerCase()),
  )
  return t(`The difference in ${names} may be chance.`, `A diferença em ${names} pode ser acaso.`)
}

/** Under what conditions a test was done: the model and how many jobs. */
export function setupOf(origin: Origin, files: boolean, speech: Speech): string {
  const { language, t } = speech
  const count = int(language, origin.items)
  const model = origin.model?.replace(/^Claude /, '')
  return [
    model && origin.name[language].includes(model) ? undefined : origin.model,
    files ? t(`${count} examples`, `${count} exemplos`) : t(`${count} jobs`, `${count} tarefas`),
  ]
    .filter(Boolean)
    .join(' · ')
}

const LONGEST_NAME = 12

/** What stands above the first number: "without", or the name of the usual way when it is a short one. */
export const withoutName = ({ yardstick }: Entry, { language, t }: Speech): string => {
  const name = yardstick?.[language]
  return name && name.length <= LONGEST_NAME ? name : t('Without', 'Sem')
}
