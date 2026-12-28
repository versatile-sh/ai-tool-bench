import { dataVersion, suiteData } from '../../../src/data/store.server.ts'
import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'
import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { suites } from '../../../src/suites.ts'
import { evalOf } from '../../../src/data/evals.server.ts'
import { changeOf, offered } from '../people/result.ts'
import { resultOf } from '../people/result.server.ts'
import { share } from '../score/words.ts'
import { rightWays, type RightWay } from '../summary/right.ts'

/** A job where more right work counts and not a lower price: what to use, what came out, and the test. */
export type Beyond = {
  id: 'memory' | 'safety'
  job: Words
  /** What to use for it, and how that stands in a few words. */
  use: Words
  won: { tone: Tone; text: Words }
  /** What our own program does not call for it, and why in a few words. */
  tested: Words
  tool?: string
  lost: { tone: Tone; text: Words }
  said: Words[]
  test?: { name: Words; href: string }
}

const both = (say: (language: LanguageId) => string): Words => ({ en: say('en'), 'pt-br': say('pt-br') })

const MEMORY = { test: 'memory-said', tool: 'ai-memory' }
const SKILL = { name: 'security-and-hardening', by: 'addy-osmani' }

/** "15 of 20", in the words of each language. */
const counted = (language: LanguageId, passed: number, all: number): string =>
  `${int(language, passed)} ${language === 'en' ? 'of' : 'de'} ${int(language, all)}`

const passedIn = ({ checked, right }: RightWay) => checked ?? right

/** Whether the memory remembers better than the one that Claude Code has, by the verdict of the engine. */
function memory(): Beyond | undefined {
  const entry = suites
    .flatMap((suite) => suiteData(suite).cases)
    .find(({ id, tool }) => id === MEMORY.test && tool === MEMORY.tool)
  const ways = entry ? rightWays(entry.standings) : []
  const [own, tool] = ['own-memory', MEMORY.tool].map((arm) => ways.find((way) => way.arm === arm))
  const pair = entry?.comparisons.find(({ arm, against }) => arm === MEMORY.tool && against === 'own-memory')
  if (!own || !tool || !pair || pair.outcomes.some(({ verdict }) => verdict === 'better')) return undefined
  const [plain, with_] = [passedIn(own), passedIn(tool)]
  const found = evalOf(MEMORY.test)
  return {
    id: 'memory',
    job: { en: 'Remember an earlier session', 'pt-br': 'Lembrar de uma sessão anterior' },
    use: { en: 'The memory of Claude Code', 'pt-br': 'A memória do Claude Code' },
    won: {
      tone: 'even',
      text: { en: 'nothing better is proven', 'pt-br': 'nada melhor está comprovado' },
    },
    tested: { en: MEMORY.tool, 'pt-br': MEMORY.tool },
    tool: MEMORY.tool,
    lost: {
      tone: 'even',
      text: { en: 'not proven to remember better', 'pt-br': 'sem prova de que lembra melhor' },
    },
    said: [
      {
        en: `It is not proven that ${MEMORY.tool} remembers better than the memory that Claude Code already has.`,
        'pt-br': `Não está comprovado que o ${MEMORY.tool} lembra melhor do que a memória que o Claude Code já tem.`,
      },
      {
        en: `Jobs that passed our check: ${counted('en', with_.passed, with_.total)} with it, ${counted('en', plain.passed, plain.total)} with that memory.`,
        'pt-br': `Tarefas que passaram na nossa conferência: ${counted('pt-br', with_.passed, with_.total)} com ele, ${counted('pt-br', plain.passed, plain.total)} com essa memória.`,
      },
      ...(tool.checked && own.checked
        ? [
            {
              en: `Where our readers had to agree, too: ${counted('en', tool.right.passed, tool.right.total)} against ${counted('en', own.right.passed, own.right.total)}.`,
              'pt-br': `Quando os leitores também precisavam concordar: ${counted('pt-br', tool.right.passed, tool.right.total)} contra ${counted('pt-br', own.right.passed, own.right.total)}.`,
            },
          ]
        : []),
    ],
    test: found && { name: found.name, href: found.page },
  }
}

/** Whether a skill makes safer code than one plain sentence; nothing once the skill is proven to do more. */
function safety(): Beyond | undefined {
  const result = resultOf(SKILL.name)
  const main = result?.measures.find(({ decides }) => decides)
  const price = result?.measures.find(({ kind }) => kind === 'price')
  const totals = result?.totals
  if (!result || !main || !price || !totals || result.findings.skill !== 'better') return undefined
  if (result.findings.sentence !== 'better' || !offered(result.findings, main)) return undefined
  const { alone, sentence, skill } = totals.main.sides
  const more = (language: LanguageId, side: 'sentence' | 'skill'): string =>
    share(language, changeOf(price, side) ?? 0)
  const kept = totals.kept?.sides
  return {
    id: 'safety',
    job: { en: 'Write code that resists attacks', 'pt-br': 'Escrever código que resiste a ataques' },
    use: { en: 'One plain sentence', 'pt-br': 'Uma frase simples' },
    won: {
      tone: 'good',
      text: both((language) =>
        language === 'en'
          ? `stops ${counted(language, sentence.right, sentence.of)} attacks`
          : `barra ${counted(language, sentence.right, sentence.of)} ataques`,
      ),
    },
    tested: { en: `the skill ${SKILL.name}`, 'pt-br': `a skill ${SKILL.name}` },
    lost: {
      tone: 'even',
      text: { en: 'one sentence stops more', 'pt-br': 'uma frase barra mais' },
    },
    said: [
      {
        en: `Attacks stopped: ${int('en', alone.right)} by Claude alone, ${int('en', skill.right)} with the skill, ${int('en', sentence.right)} with one plain sentence, each of ${int('en', sentence.of)}.`,
        'pt-br': `Ataques barrados: ${int('pt-br', alone.right)} pelo Claude sozinho, ${int('pt-br', skill.right)} com a skill, ${int('pt-br', sentence.right)} com uma frase simples, cada um de ${int('pt-br', sentence.of)}.`,
      },
      both((language) =>
        language === 'en'
          ? `Both cost more: a typical job is ${more(language, 'skill')} more expensive with the skill and ${more(language, 'sentence')} with the sentence.`
          : `As duas custam mais: uma tarefa típica fica ${more(language, 'skill')} mais cara com a skill e ${more(language, 'sentence')} com a frase.`,
      ),
      ...(kept
        ? [
            {
              en: `Normal use that still works: ${int('en', kept.skill.right)} with the skill and ${int('en', kept.sentence.right)} with the sentence, of ${int('en', kept.sentence.of)}.`,
              'pt-br': `Uso normal que continua funcionando: ${int('pt-br', kept.skill.right)} com a skill e ${int('pt-br', kept.sentence.right)} com a frase, de ${int('pt-br', kept.sentence.of)}.`,
            },
          ]
        : []),
    ],
    test: {
      name: { en: 'The skill and the sentence', 'pt-br': 'A skill e a frase' },
      href: `/skills/${SKILL.by}/${SKILL.name}`,
    },
  }
}

let known: { version: string; found: Beyond[] } | undefined

/** The jobs where the price is not the question, worked out once for each version of the data; one without its result is left out. */
export function beyond(): Beyond[] {
  const version = dataVersion()
  if (known?.version !== version) known = { version, found: [memory(), safety()].flatMap((one) => one ?? []) }
  return known.found
}
