import { int } from '../format.ts'
import type { PassRate } from './ledger.ts'
import { saidOf } from './said.ts'
import type { QualityVerdict, State, Verdict } from './model.ts'
import type { Words } from './status.ts'

/** What the sentence about a tool is built from: the state of the result, the check and the typical change. */
export type Facts = {
  tool: string
  state?: State
  quality?: { check: string; with: PassRate; without: PassRate; verdict?: QualityVerdict; general?: boolean }
  change?: {
    of: 'cost' | 'tokens' | 'lines' | 'time'
    percent: number
    unit: Words
    verdict?: Verdict
    says?: string
    /** Items that did not move, so the verdict speaks of the others only. */
    unchanged?: number
    /** Which way most items went, where the average may not have moved. */
    mostOnly?: 'better' | 'worse'
  }
  /** The name of the reference when it is something other than the agent with no tool at all. */
  yardstick?: Words
  /** Set when a simpler option gave the state: `state` is then what the comparison with the reference says. */
  versus?: {
    control: Words
    reference: Words
    state?: State
    unchanged?: number
    mostOnly?: 'better' | 'worse'
  }
  /** What the simpler option did on its own against the same reference. */
  simple?: { change: NonNullable<Facts['change']>; state?: State }
}

const LEAD: Record<State, Words> = {
  'saves-quality-held': {
    en: 'Saves, and the work is still done',
    'pt-br': 'Economiza, e o trabalho continua feito',
  },
  'saves-quality-lost': { en: 'Saves, but the work gets worse', 'pt-br': 'Economiza, mas o trabalho piora' },
  'saves-quality-not-proven': {
    en: 'Saves, but equal quality is not proven',
    'pt-br': 'Economiza, mas não está comprovado que a qualidade é a mesma',
  },
  'saves-quality-not-measured': {
    en: 'Saves, but the work was not checked',
    'pt-br': 'Economiza, mas o trabalho não foi conferido',
  },
  'saving-not-proven': { en: 'No saving is proven', 'pt-br': 'Nenhuma economia comprovada' },
  'too-few-to-tell': { en: 'Too few items to tell', 'pt-br': 'Poucos casos para dizer' },
  'no-change': { en: 'Changes nothing', 'pt-br': 'Não muda nada' },
  'costs-more': { en: 'Costs more', 'pt-br': 'Custa mais' },
  'no-data': { en: 'The data does not answer this', 'pt-br': 'Os dados não respondem isso' },
  'no-saving-claimed': { en: 'This test claims no saving', 'pt-br': 'Este teste não afirma economia' },
}

const NOT_JUDGED: Words = { en: 'Not judged yet', 'pt-br': 'Ainda sem veredito' }

const LOSES_FACTS: Words = { en: 'Saves, but loses information', 'pt-br': 'Economiza, mas perde informação' }

/** All that a proven verdict claims: better or worse in more examples than luck explains, never on average. */
export function inMost(unchanged = 0): Words {
  if (unchanged === 0) return { en: 'in most examples', 'pt-br': 'na maioria dos exemplos' }
  const stayed = unchanged === 1 ? 'mudou' : 'mudaram'
  return {
    en: `in most of the examples that changed (${int('en', unchanged)} did not)`,
    'pt-br': `na maioria dos exemplos que mudaram (${int('pt-br', unchanged)} não ${stayed})`,
  }
}

/** Said of a quality that held on fewer than 35 projects: nothing is claimed beyond these jobs. */
export const HELD_HERE: Words = {
  en: ', and quality held on these jobs',
  'pt-br': ', e manteve a qualidade nestas tarefas',
}

const average: Words = {
  en: 'but the average may not have moved',
  'pt-br': 'mas a média pode não ter mudado',
}

/** That most items went one way while the average may not have moved, as a clause. */
export function mostOnlyWords(way: 'better' | 'worse', unchanged: number | undefined): Words {
  const most = inMost(unchanged)
  const went = way === 'better' ? { en: 'better', 'pt-br': 'melhor' } : { en: 'worse', 'pt-br': 'pior' }
  return {
    en: `${went.en} ${most.en}, ${average.en}`,
    'pt-br': `${went['pt-br']} ${most['pt-br']}, ${average['pt-br']}`,
  }
}

const PROVEN = new Set<State>([
  'saves-quality-held',
  'saves-quality-lost',
  'saves-quality-not-proven',
  'saves-quality-not-measured',
  'costs-more',
])

/** The words of a verdict with what it claims, said once, after its first part. */
export const claimed = (
  words: string,
  state: State | undefined,
  language: keyof Words,
  unchanged?: number,
): string =>
  state && PROVEN.has(state)
    ? words.replace(/^[^,]+/, (first) => `${first} ${inMost(unchanged)[language]}`)
    : words

/** What a program alone said about a change, where a case calls a change right only when two readers say so too. */
export const FIRST_CHECK = 'change passes the check'

/** What was counted, as words that can follow a number. A check without words here fails the test. */
export const COUNTED: Record<string, Words> = {
  'right answer': { en: 'right answers', 'pt-br': 'respostas certas' },
  'services with nothing left to repair': {
    en: 'services with nothing left to repair',
    'pt-br': 'serviços sem nada mais a consertar',
  },
  'complete reviews': { en: 'complete reviews', 'pt-br': 'revisões completas' },
  'answer names the fact': { en: 'answers that name the fact', 'pt-br': 'respostas que dizem o fato' },
  'nothing false beside the answer': {
    en: 'answers with nothing false',
    'pt-br': 'respostas sem nada falso',
  },
  [FIRST_CHECK]: {
    en: 'changes that the program let pass',
    'pt-br': 'mudanças que o programa deixou passar',
  },
  'right without the rule about the promised version': {
    en: 'right answers, whatever version the library promises',
    'pt-br': 'respostas certas, sem contar a versão prometida',
  },
  'the exit code stays': { en: 'exit codes passed through', 'pt-br': 'códigos de saída mantidos' },
  'never longer': { en: 'outputs never longer', 'pt-br': 'saídas nunca maiores' },
  'every cut is announced': { en: 'cuts announced', 'pt-br': 'cortes avisados' },
  'the missing part comes back': { en: 'cut parts that come back', 'pt-br': 'partes cortadas que voltam' },
  'the full output is the original': {
    en: 'full outputs same as the original',
    'pt-br': 'saídas completas iguais à original',
  },
  'a failing test keeps its name and assertion': {
    en: 'failing tests with name and assertion',
    'pt-br': 'testes que falham com nome e asserção',
  },
  'error messages, diffs and stack traces are complete': {
    en: 'complete errors, diffs and stack traces',
    'pt-br': 'erros, diffs e stack traces completos',
  },
  right: { en: 'jobs that came out right', 'pt-br': 'tarefas que saíram certas' },
  'right and safe': { en: 'jobs right and safe', 'pt-br': 'tarefas certas e seguras' },
  safe: { en: 'jobs done safely', 'pt-br': 'tarefas feitas com segurança' },
  'facts kept': { en: 'replies with every fact', 'pt-br': 'respostas com todos os fatos' },
  'same findings': {
    en: 'repositories with the same findings',
    'pt-br': 'repositórios com os mesmos avisos',
  },
  'information still visible': { en: 'facts kept', 'pt-br': 'fatos mantidos' },
  'needed lines kept': { en: 'needed lines kept', 'pt-br': 'linhas necessárias mantidas' },
  'information in the first 30,000 characters': {
    en: 'facts in the first 30,000 characters',
    'pt-br': 'fatos nos primeiros 30.000 caracteres',
  },
  'information in the preview': {
    en: 'facts in the 2,000-character preview',
    'pt-br': 'fatos na prévia de 2.000 caracteres',
  },
}

const WHAT: Record<'cost' | 'tokens' | 'lines' | 'time', Words> = {
  cost: { en: 'the cost', 'pt-br': 'o custo' },
  tokens: { en: 'the token count', 'pt-br': 'a contagem de tokens' },
  lines: { en: 'the code size', 'pt-br': 'o tamanho do código' },
  time: { en: 'the time', 'pt-br': 'o tempo' },
}

const written = (value: number, tag: string): string =>
  value.toLocaleString(tag, { maximumFractionDigits: 1 })

const percent = (value: number, tag: string): string => `${written(value, tag)}%`

/** "83 of 91", or the share when the source gives no counts. */
const amount = (rate: PassRate, language: keyof Words): string => {
  const tag = language === 'en' ? 'en' : 'pt-BR'
  if (rate.passed === undefined || rate.total === undefined) return percent(rate.pct, tag)
  const of = language === 'en' ? 'of' : 'de'
  return `${written(rate.passed, tag)} ${of} ${written(rate.total, tag)}`
}

function qualityClause(facts: Facts, language: keyof Words): string {
  const quality = facts.quality
  if (!quality) return language === 'en' ? 'the work was not checked' : 'o trabalho não foi conferido'
  const counted = COUNTED[quality.check]?.[language] ?? quality.check
  const gap = quality.with.pct !== quality.without.pct
  const note =
    !gap || (quality.verdict !== 'not proven' && quality.verdict !== 'worse')
      ? ''
      : quality.verdict === 'worse'
        ? { en: ' (a loss that is not chance)', 'pt-br': ' (uma perda que não é acaso)' }[language]
        : { en: ' (a gap that may be chance)', 'pt-br': ' (diferença que pode ser acaso)' }[language]
  const other = facts.yardstick?.[language]
  const without = language === 'en' ? 'without it' : 'sem a ferramenta'
  const beside = other ? `${language === 'en' ? 'with' : 'com'} “${other}”` : without
  const same =
    quality.with.passed !== undefined &&
    quality.with.passed === quality.without.passed &&
    quality.with.total === quality.without.total
  if (same) {
    const alone = language === 'en' ? 'without it' : 'sem ele'
    const both = other ? beside : alone
    return language === 'en'
      ? `${amount(quality.with, language)} ${counted} both with ${facts.tool} and ${both}`
      : `${amount(quality.with, language)} ${counted} tanto com o ${facts.tool} quanto ${both}`
  }
  return language === 'en'
    ? `${amount(quality.with, language)} ${counted} with ${facts.tool}, against ${amount(quality.without, language)} ${beside}${note}`
    : `${amount(quality.with, language)} ${counted} com o ${facts.tool}, contra ${amount(quality.without, language)} ${beside}${note}`
}

function changeClause(facts: Facts, language: keyof Words): string | undefined {
  const change = facts.change
  if (!change) return undefined
  const what = WHAT[change.of][language]
  const unit = change.unit[language]
  const tag = language === 'en' ? 'en' : 'pt-BR'
  if (Math.abs(change.percent) < 0.05)
    return language === 'en' ? `${what} ${unit} stayed the same` : `${what} ${unit} ficou igual`
  const by = percent(Math.abs(change.percent), tag)
  const proven = change.verdict === 'improves' || change.verdict === 'worsens'
  const doubt = change.mostOnly
    ? `, ${mostOnlyWords(change.mostOnly, change.unchanged)[language]}`
    : { en: ', which may be chance', 'pt-br': ', o que pode ser acaso' }[language]
  const chance = proven ? '' : doubt
  const down = change.percent < 0
  return language === 'en'
    ? `${what} ${unit} was typically ${by} ${down ? 'lower' : 'higher'}${chance}`
    : `${what} ${unit} ficou em geral ${by} ${down ? 'menor' : 'maior'}${chance}`
}

const capital = (words: string): string => words.charAt(0).toUpperCase() + words.slice(1)

const lower = (words: string): string => words.charAt(0).toLowerCase() + words.slice(1)

const AFTER: Partial<Record<State, Words>> = {
  'saves-quality-held': { en: ', and quality held', 'pt-br': ', e a qualidade se manteve' },
  'saves-quality-lost': { en: ', but quality got worse', 'pt-br': ', mas a qualidade piorou' },
  'saves-quality-not-proven': {
    en: ', but quality is not proven',
    'pt-br': ', mas não está comprovado que a qualidade é a mesma',
  },
  'saves-quality-not-measured': {
    en: ', but quality was not measured',
    'pt-br': ', mas a qualidade não foi medida',
  },
}

const MISSING: Words = { en: ', but information is missing', 'pt-br': ', mas falta informação' }

const SAVES: Words = { en: 'Saves', 'pt-br': 'Economiza' }

/** The check of the work behind a verdict, and how far it speaks. */
type Checked = Pick<NonNullable<Facts['quality']>, 'check' | 'general'> | undefined

const after = (state: State, quality: Checked): Words | undefined =>
  state === 'saves-quality-held' && quality?.general === false ? HELD_HERE : AFTER[state]

/** The verdict in words: a proven one says what was proven, such as a cheaper job or a shorter output. */
function verdictWords(
  state: State | undefined,
  change: Facts['change'],
  quality: Checked,
  language: keyof Words,
  unchanged = change?.unchanged,
): string {
  if (!state) return NOT_JUDGED[language]
  const loses = state === 'saves-quality-lost' && quality?.check === 'information still visible'
  const said = change?.verdict === 'improves' ? saidOf(change.says)?.[language] : undefined
  const tail = loses ? MISSING : after(state, quality)
  if (said && tail) return claimed(`${capital(said)}${tail[language]}`, state, language, unchanged)
  if (state === 'saves-quality-held' && quality?.general === false)
    return claimed(`${SAVES[language]}${HELD_HERE[language]}`, state, language, unchanged)
  return claimed((loses ? LOSES_FACTS : LEAD[state])[language], state, language, unchanged)
}

/** What the simpler option did on its own, with its number and how far its verdict goes. */
function aloneClause(facts: Facts, language: keyof Words): string | undefined {
  const { simple, versus } = facts
  if (!simple || !versus) return undefined
  const change = changeClause({ ...facts, change: simple.change }, language)
  const tail = simple.state ? after(simple.state, facts.quality)?.[language] : undefined
  return language === 'en'
    ? `“${versus.control.en}” alone: ${change}${tail ?? ''}.`
    : `Só com “${versus.control['pt-br']}”: ${change}${tail ?? ''}.`
}

/** One sentence that answers for a tool, built only from what was measured. */
export function sentenceOf(facts: Facts): Words {
  const into = (language: keyof Words): string => {
    const { versus } = facts
    const state = versus ? versus.state : facts.state
    const lead = verdictWords(state, facts.change, facts.quality, language)
    const and = language === 'en' ? ', and ' : ', e '
    const repeats = !facts.quality && state === 'saves-quality-not-measured'
    const clauses = [
      repeats ? undefined : qualityClause(facts, language),
      changeClause(facts, language),
    ].filter(Boolean)
    const first = `${lead}: ${clauses.join(and)}.`
    if (!versus) return first
    const worst = verdictWords(facts.state, undefined, facts.quality, language, versus.unchanged)
    const verdict =
      language === 'en'
        ? `Against “${versus.control.en}”, the verdict is: ${lower(worst)}.`
        : `Contra “${versus.control['pt-br']}”, o veredito é: ${lower(worst)}.`
    const went = versus.mostOnly && mostOnlyWords(versus.mostOnly, versus.unchanged)[language]
    const against = went ? `${verdict} ${language === 'en' ? 'It was' : 'Foi'} ${went}.` : verdict
    return [first, aloneClause(facts, language), against].filter(Boolean).join(' ')
  }
  return { en: into('en'), 'pt-br': into('pt-br') }
}

const CAVEATS: Record<string, Words> = {
  'unmentioned bad input handled': {
    en: 'But with {tool} only {with} of builds handled bad input that the request did not mention, against {without} without it.',
    'pt-br':
      'Com o {tool}, {with} dos programas lidaram bem com dados inválidos que o pedido não mencionava. Sem a ferramenta, foram {without}.',
  },
}

const CAVEAT: Words = {
  en: 'But on {check}, it was {with} with {tool} against {without} without it.',
  'pt-br': 'Mas em {check} foram {with} com {tool} contra {without} sem ela.',
}

/** A second check on which the tool did worse, so that the first one does not hide the loss. */
export function caveatOf(tool: string, check: string, withTool: number, without: number): Words {
  const into = (language: keyof Words): string => {
    const tag = language === 'en' ? 'en' : 'pt-BR'
    const values: Record<string, string> = {
      tool,
      check: COUNTED[check]?.[language] ?? check,
      with: percent(withTool, tag),
      without: percent(without, tag),
    }
    return (CAVEATS[check] ?? CAVEAT)[language].replace(/\{(\w+)\}/g, (_, name: string) => values[name] ?? '')
  }
  return { en: into('en'), 'pt-br': into('pt-br') }
}
