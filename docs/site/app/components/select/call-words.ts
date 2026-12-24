import { PROGRAM } from '../../../src/data/program.ts'
import type { Words } from '../../../src/data/status.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { small } from '../best/words.ts'
import { displayTool } from '../bench.tsx'
import type { OfTool } from './data.server.ts'

/** What our own program does with a tool: it calls it, it asks a person first, it waits for a test, or it leaves it off. */
export type CallKind = 'wins' | 'asks' | 'waits' | 'off'

/** One true sentence about a tool, with commands between backticks. */
export type CallWords = { kind: CallKind; sentence: Words }

/** Why a tool stays off, inside a sentence, by the question that said no. */
export const BECAUSE: Record<string, Words> = {
  mixed: { en: 'its test mixes several jobs', 'pt-br': 'o teste mistura várias tarefas' },
  'too-few': { en: 'there are too few examples', 'pt-br': 'há poucos exemplos' },
  'first-part': { en: 'only a first part is recorded', 'pt-br': 'só uma primeira parte está gravada' },
  'no-saving': { en: 'no saving is proven', 'pt-br': 'nenhuma economia está comprovada' },
  'no-quality': { en: 'something gets lost', 'pt-br': 'algo se perde' },
  fragile: { en: 'one single example changes the answer', 'pt-br': 'um único exemplo muda a resposta' },
  'simpler-way': {
    en: 'a simple way without it may do as well',
    'pt-br': 'um jeito simples, sem a ferramenta, pode bastar',
  },
  luck: { en: 'the win may be luck', 'pt-br': 'o ganho pode ser sorte' },
  'loses-in-whole-jobs': { en: 'it loses in whole jobs', 'pt-br': 'as tarefas inteiras saem perdendo' },
  'better-side': { en: 'another setting saves more', 'pt-br': 'outra opção economiza mais' },
  'no-test': { en: 'there is no test yet', 'pt-br': 'ainda não há teste' },
}

const SEVERAL: Words = {
  en: 'no call has passed every question',
  'pt-br': 'nenhuma chamada passou em todas as perguntas',
}

/** What the button of every call says. */
export const USE: Words = { en: `Use ${PROGRAM}`, 'pt-br': `Usar o ${PROGRAM}` }

/** What it does with every tool: the sentence for a page that is about no single one. */
export const EVERY: Words = {
  en: `${PROGRAM} calls each tool only where it wins.`,
  'pt-br': `O ${PROGRAM} só chama cada ferramenta onde ela ganha.`,
}

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

/** Where it does so: the commands and the kinds of pasted text, joined as a person says them. */
const placesOf = ({ typed, pasted }: OfTool, standing: 'on' | 'asks'): Words =>
  both((language) =>
    new Intl.ListFormat(language, { type: 'conjunction' }).format([
      ...typed[standing].map((command) => `${language === 'en' ? 'for' : 'em'} \`${command[language]}\``),
      ...pasted
        .filter((row) => row.standing === standing)
        .map(({ inside }) => `${language === 'en' ? 'for' : 'com'} ${inside[language]}`),
    ]),
  )

function wins(name: string, of: OfTool, all: boolean, asks: boolean): Words {
  if (of.sessions)
    return {
      en: `${PROGRAM} starts a session with ${name}, because it wins.`,
      'pt-br': `O ${PROGRAM} começa a sessão com ${name}, porque ganha.`,
    }
  const [where, first] = [placesOf(of, 'on'), placesOf(of, 'asks')]
  return {
    en: `${PROGRAM} calls ${name} ${all ? '' : 'only '}${where.en}, where it wins.${asks ? ` It asks you first ${first.en}.` : ''}`,
    'pt-br': `O ${PROGRAM} ${all ? '' : 'só '}chama ${name} ${where['pt-br']}, onde ganha.${asks ? ` Ele pergunta antes ${first['pt-br']}.` : ''}`,
  }
}

/** Why it calls the tool nowhere: the one question that said no, or that several did; a call without a test says nothing. */
function whyOff({ off, pasted }: OfTool): Words | undefined {
  const all = [...off, ...pasted.filter(({ standing }) => standing === 'off')]
  const tested = all.filter(({ reason }) => reason !== 'no-test')
  const [first, ...others] = tested.length > 0 ? tested : all
  if (!first) return undefined
  if (others.some(({ reason }) => reason !== first.reason)) return SEVERAL
  return BECAUSE[first.reason] ?? both((language) => small(first.no[language]))
}

/** What our own program does with this tool today, in one sentence that the list of decisions carries. */
export function callOf(of: OfTool): CallWords {
  const { counts, pasted } = of
  const name = displayTool(of.tool)
  const standings = pasted.map(({ standing }) => standing)
  const has = (one: 'on' | 'asks' | 'waits'): boolean => counts[one] > 0 || standings.includes(one)
  const every = (one: 'on' | 'asks'): boolean =>
    counts[one] === counts.all && standings.every((standing) => standing === one)
  if (has('on')) return { kind: 'wins', sentence: wins(name, of, every('on'), has('asks')) }
  if (has('asks')) {
    const where = every('asks') || of.sessions ? undefined : placesOf(of, 'asks')
    return {
      kind: 'asks',
      sentence: {
        en: `${PROGRAM} asks you before it calls ${name}${where ? ` ${where.en}` : ''}, because something gets lost.`,
        'pt-br': `O ${PROGRAM} pergunta antes de chamar ${name}${where ? ` ${where['pt-br']}` : ''}, porque algo se perde.`,
      },
    }
  }
  if (has('waits'))
    return {
      kind: 'waits',
      sentence: {
        en: `${PROGRAM} does not call ${name} yet: the last proof is missing, a test with whole jobs.`,
        'pt-br': `O ${PROGRAM} ainda não chama ${name}: falta a última prova, um teste com tarefas inteiras.`,
      },
    }
  const why = whyOff(of)
  return {
    kind: 'off',
    sentence: why
      ? {
          en: `${PROGRAM} leaves ${name} off, because ${why.en}.`,
          'pt-br': `O ${PROGRAM} deixa ${name} de fora, porque ${why['pt-br']}.`,
        }
      : { en: `${PROGRAM} does not call ${name} yet.`, 'pt-br': `O ${PROGRAM} ainda não chama ${name}.` },
  }
}
