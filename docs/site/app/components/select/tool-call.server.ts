import { PROGRAM, PROGRAM_ID } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { displayTool } from '../bench.tsx'
import { EVERY } from './call-words.ts'
import { capital } from '../score/words.ts'
import { best, type Dearer } from '../best/data.server.ts'
import {
  groupsOf,
  isPasted,
  moreWords,
  select,
  type CallRow,
  type PastedRow,
  type Select,
} from './data.server.ts'

/** What our own program does with one tool, and why in one or two short sentences; commands stand between backticks. */
export type ToolWords = { title: Words; why?: Words }

/** One place where the program could call a tool: a command, a text that a person pastes or a question. */
type Place = Pick<CallRow, 'name' | 'standing' | 'next' | 'reason' | 'said'> & {
  /** The place without the name of the tool, such as "for `wc -l`"; absent where the call is the tool itself. */
  at?: Words
  command: boolean
  /** What its text loses, with the count. */
  loses?: Words
}

const NO_TEST = 'no-test'

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

function placeOf(tool: string, row: CallRow | PastedRow): Place {
  const { name, typed, standing, next, reason, said, loses } = row
  const start = `${displayTool(tool)} `
  const own = name.en.startsWith(start) && name['pt-br'].startsWith(start)
  const rest = own ? both((language) => name[language].slice(start.length)) : undefined
  const at = isPasted(row)
    ? { en: `for ${row.inside.en}`, 'pt-br': `com ${row.inside['pt-br']}` }
    : typed && { en: `for \`${typed.en}\``, 'pt-br': `em \`${typed['pt-br']}\`` }
  return { name, standing, next, reason, said, at: at ?? rest, command: typed !== undefined, loses }
}

/** Every place of a tool once, by the way that came the furthest there. */
const placesOf = (tool: string, { rows }: Pick<Select, 'rows'>): Place[] =>
  groupsOf(
    rows.filter((row) => row.tool === tool || (row.ours === true && row.id.startsWith(`${tool}.`))),
    (row) => (isPasted(row) ? row.inside.en : (row.typed?.en ?? row.id)),
  ).flatMap(([, [first]]) => (first ? [placeOf(tool, first)] : []))

/** The places by their reason: those with a test first, then the reason that most of them share. */
const reasonsOf = (places: Place[]): Place[][] =>
  groupsOf(places, ({ reason }) => reason)
    .toSorted(
      ([a, some], [b, others]) =>
        Number(a === NO_TEST) - Number(b === NO_TEST) || others.length - some.length,
    )
    .map(([, own]) => own)

const listed = (language: LanguageId, all: Words[]): string =>
  new Intl.ListFormat(language, { type: 'conjunction' }).format(all.map((one) => one[language]))

/** The tool with the places where it is called, as a person says them: "rtk only for `wc -l`". */
const calledOf = (tool: string, places: Place[], only = false): Words =>
  both((language) => {
    const at = places.flatMap((place) => place.at ?? [])
    if (at.length < places.length)
      return listed(
        language,
        places.map(({ name }) => name),
      )
    const name = displayTool(tool)
    return language === 'en'
      ? `${name} ${only ? 'only ' : ''}${listed(language, at)}`
      : `o ${name} ${listed(language, at)}`
  })

/** What the program does at the places that came the furthest; `every` place of the tool may be one of them. */
function titleOf(tool: string, own: Place[], every: boolean): Words {
  const name = displayTool(tool)
  const standing = own[0]?.standing
  if (standing === 'on') {
    const called = calledOf(tool, own, !every)
    const next = own.every((place) => place.next)
    return {
      en: `${PROGRAM} calls ${called.en}${next ? ' from its next version on' : ''}, where it wins.`,
      'pt-br': `O ${PROGRAM} ${every ? '' : 'só '}chama ${called['pt-br']}${next ? ' a partir da próxima versão' : ''}, onde ganha.`,
    }
  }
  if (standing === 'asks') {
    const called = every ? { en: name, 'pt-br': `o ${name}` } : calledOf(tool, own)
    return {
      en: `${PROGRAM} asks you before it calls ${called.en}.`,
      'pt-br': `O ${PROGRAM} pergunta antes de chamar ${called['pt-br']}.`,
    }
  }
  if (standing === 'waits')
    return {
      en: `${PROGRAM} does not call ${name} by itself yet.`,
      'pt-br': `O ${PROGRAM} ainda não chama o ${name} sozinho.`,
    }
  return own.some(({ reason }) => reason !== NO_TEST)
    ? { en: `${PROGRAM} does not call ${name}.`, 'pt-br': `O ${PROGRAM} não chama o ${name}.` }
    : { en: `${PROGRAM} does not call ${name} yet.`, 'pt-br': `O ${PROGRAM} ainda não chama o ${name}.` }
}

/** One place by its name, several by their number. */
function whereOf(language: LanguageId, places: Place[]): string {
  const [first] = places
  const one = places.length === 1
  if (one && first?.at) return first.at[language]
  const command = places.every((place) => place.command)
  const count = int(language, places.length)
  if (language === 'en') return `for ${count} other ${command ? 'command' : 'call'}${one ? '' : 's'}`
  const [single, many] = command ? ['outro comando', 'outros comandos'] : ['outra chamada', 'outras chamadas']
  return `em ${count} ${one ? single : many}`
}

/** One sentence for each reason why it asks or waits somewhere else, and one for everything that stays off. */
function restOf(language: LanguageId, tool: string, places: Place[]): string[] {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const [first] = places
  if (!first) return []
  const reasons = reasonsOf(places).toSorted((a, b) => b.length - a.length)
  if (first.standing === 'off') {
    const said = reasons[0]?.[0]?.said[language]
    const where = whereOf(language, places)
    const mainly = reasons.length > 1 ? t('mainly ', 'principalmente ') : ''
    return [
      t(
        `It stays off ${where}, ${mainly}because ${said}.`,
        `O ${displayTool(tool)} fica de fora ${where}, ${mainly}porque ${said}.`,
      ),
    ]
  }
  return reasons.map((own) => {
    const [where, said] = [whereOf(language, own), own[0]?.said[language]]
    return first.standing === 'asks'
      ? t(`It asks you first ${where}: ${said}.`, `${capital(where)}, pergunta antes: ${said}.`)
      : t(`Not yet ${where}: ${said}.`, `${capital(where)}, ainda não: ${said}.`)
  })
}

/** What the program does with one tool, by the calls that it has for it today; a tool that makes jobs dearer says that first. */
export function callOf(tool: string, { rows }: Pick<Select, 'rows'>, dearer: Dearer[] = []): ToolWords {
  if (tool === PROGRAM_ID) return { title: EVERY }
  const places = placesOf(tool, { rows })
  const of = (standing: Place['standing']): Place[] => places.filter((place) => place.standing === standing)
  const [on, asks, waits, off] = [of('on'), of('asks'), of('waits'), of('off')]
  const own = [on, asks, waits, off].find((some) => some.length > 0)
  if (!own) return { title: titleOf(tool, [], true) }
  const title = titleOf(tool, own, own.length === places.length)
  const costly = own === off ? dearer.find((one) => one.tool === tool) : undefined
  if (costly) return { title, why: moreWords(costly.change) }
  const [only] = own
  if (own === off && own.length === 1 && only?.reason === 'no-quality' && only.loses)
    return { title, why: { en: `It ${only.loses.en}.`, 'pt-br': `Ele ${only.loses['pt-br']}.` } }
  const [main, ...others] = reasonsOf(own)
  const tested = others.some(([other]) => other?.reason !== NO_TEST)
  const why = both((language) => {
    const said = main?.[0]?.said[language] ?? ''
    if (own === on) return [asks, waits, off].flatMap((some) => restOf(language, tool, some)).join(' ')
    if (own === off && tested)
      return `${language === 'en' ? 'The main reason' : 'O motivo principal'}: ${said}.`
    const rest = own === asks ? [waits, off].flatMap((some) => restOf(language, tool, some)) : []
    return [`${capital(said)}.`, ...rest].join(' ')
  })
  return why.en ? { title, why } : { title }
}

/** What the program does with one tool today; nothing before the benchmark has chosen. */
export function callOfTool(tool: string): ToolWords | undefined {
  const found = select()
  return found && callOf(tool, found, best()?.dearer)
}
