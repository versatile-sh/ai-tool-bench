import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { small } from '../best/words.ts'
import { displayTool } from '../bench.tsx'
import type { OfTool, PastedRow } from './data.server.ts'
import { countWords, type Said } from './words.ts'

/** The reasons of the calls that are off, each with its number as soon as there are several. */
const reasonsOf = (language: LanguageId, off: OfTool['off']): string =>
  off
    .map(({ no, count }) => `${small(no[language])}${off.length > 1 ? ` (${int(language, count)})` : ''}`)
    .join(', ')

/** What it does with a tool of which it knows one command alone, or only texts for the start of a session. */
function single(
  language: LanguageId,
  name: string,
  { counts, typed, off, sessions, pasted }: OfTool,
): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const why = reasonsOf(language, off)
  if (sessions)
    return counts.on > 0
      ? t(`starts a session with ${name} today.`, `hoje começa uma sessão com ${name}.`)
      : t(
          `does not start a session with ${name} today: ${why}.`,
          `não começa uma sessão com ${name} hoje: ${why}.`,
        )
  if (typed.asks.length > 0) {
    const where = pasted.length > 0 ? t(' at commands', ' em comandos') : ''
    return t(
      `does not call ${name} by itself${where}: whole jobs get cheaper, but the text loses something. It waits for your yes.`,
      `não chama ${name} sozinho${where}: a tarefa inteira fica mais barata, mas o texto perde algo. Ele espera o seu sim.`,
    )
  }
  const at = pasted.length > 0 ? t(' at any command', ' em nenhum comando') : ''
  return off.length > 0
    ? t(`does not call ${name}${at} today: ${why}.`, `não chama ${name}${at} hoje: ${why}.`)
    : t(
        `does not call ${name} yet: it waits for the last proof, a test with whole jobs.`,
        `ainda não chama ${name}: falta a última prova, um teste com tarefas inteiras.`,
      )
}

/** What it does with this tool for a text that a person pastes, one sentence for each kind of text. */
function forPasted(
  language: LanguageId,
  name: string,
  { standing, inside, behind, no, reason }: PastedRow,
): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const lead = t(`For ${inside.en}`, `Com ${inside['pt-br']}`)
  if (standing === 'on')
    return t(`${lead}, it calls ${name} by itself.`, `${lead}, ele chama ${name} sozinho.`)
  if (standing === 'asks')
    return t(
      `${lead}, it calls ${name} only after your yes, because something gets lost.`,
      `${lead}, ele só chama ${name} depois do seu sim, porque algo se perde.`,
    )
  const why =
    reason === 'simpler-way' && behind
      ? t(
          `it is not proven better than ${small(behind.en)}`,
          `não está provado que ganha de ${small(behind['pt-br'])}`,
        )
      : small(no[language])
  return t(`${lead}, it does not call ${name}: ${why}.`, `${lead}, ele não chama ${name}: ${why}.`)
}

/** What it does with one tool at the commands: where it calls it today, what waits and what is off. */
function atCommands(language: LanguageId, of: OfTool): string {
  const { tool, counts, typed, off, sessions, pasted } = of
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const name = displayTool(tool)
  if (counts.all === 0)
    return pasted.length > 0
      ? t(`does not call ${name} at any command.`, `não chama ${name} em nenhum comando.`)
      : t(`does not call ${name} yet.`, `ainda não chama ${name}.`)
  if (sessions || (counts.on === 0 && counts.all === 1)) return single(language, name, of)
  const names = (standing: Said): string =>
    new Intl.ListFormat(language, { type: 'conjunction' }).format(
      typed[standing].map((command) => `\`${command[language]}\``),
    )
  const all = int(language, counts.all)
  const calls =
    counts.on === 0
      ? t(
          `calls ${name} for none of ${all} commands today.`,
          `não chama ${name} em nenhum dos ${all} comandos hoje.`,
        )
      : counts.on < counts.all
        ? t(`calls ${name} only for ${names('on')} today.`, `hoje só chama ${name} em ${names('on')}.`)
        : t(`calls ${name} for ${names('on')} today.`, `hoje chama ${name} em ${names('on')}.`)
  const open = (['asks', 'waits'] as const)
    .filter((standing) => counts[standing] > 0)
    .map((standing) => `${names(standing)} ${countWords(standing, counts[standing])[language]}.`)
  const many = int(language, counts.off)
  const rest = counts.off < counts.all
  const others =
    counts.off === 1
      ? t(rest ? '1 other is off' : '1 is off', rest ? '1 outro fica de fora' : '1 fica de fora')
      : t(
          rest ? `${many} others are off` : `${many} are off`,
          rest ? `${many} outros ficam de fora` : `${many} ficam de fora`,
        )
  return [calls, ...open, ...(counts.off > 0 ? [`${others}: ${reasonsOf(language, off)}.`] : [])].join(' ')
}

/** What stands after the name of our own tool: what it does with one tool at the commands and with pasted text. */
export function lineOf(language: LanguageId, of: OfTool): string {
  const name = displayTool(of.tool)
  return [atCommands(language, of), ...of.pasted.map((one) => forPasted(language, name, one))].join(' ')
}

/** A sentence with its commands set as code. */
export const Coded = ({ children }: { children: string }) =>
  children.split('`').map((part, index) => (index % 2 === 1 ? <code key={index}>{part}</code> : part))
