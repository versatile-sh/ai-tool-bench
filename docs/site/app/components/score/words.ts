import type {
  Answer,
  Conflict,
  Filled,
  MeasureId,
  Missing,
  Phase,
  Taken,
} from '../../../src/data/scorecard.ts'
import type { Share } from '../../kit/state.tsx'
import { mostOnlyWords } from '../../../src/data/answers.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { recordedWords } from '../../../src/data/first-part.ts'
import { lossOf } from '../../../src/data/loss.ts'
import type { Words } from '../../../src/data/status.ts'
import { toneOf, WITH_CATCH } from '../../../src/data/tone.ts'
import { SIMPLER } from '../results/kinds.ts'
import { decimal, int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'

export const NAMES: Record<MeasureId, Words> = {
  right: { en: 'Right answers', 'pt-br': 'Respostas certas' },
  factsRead: { en: 'Facts kept in the text', 'pt-br': 'Fatos mantidos no texto' },
  factsAnswer: { en: 'Facts kept in the answer', 'pt-br': 'Fatos mantidos na resposta' },
  wait: { en: 'Wait', 'pt-br': 'Espera' },
  total: { en: 'Total time', 'pt-br': 'Tempo total' },
  reasoned: { en: 'Reasoning tokens', 'pt-br': 'Tokens de raciocínio' },
  thinkingCalls: { en: 'Requests with reasoning', 'pt-br': 'Pedidos com raciocínio' },
  requests: { en: 'Requests to the AI', 'pt-br': 'Pedidos à IA' },
  toolCalls: { en: 'Tool uses', 'pt-br': 'Usos de ferramenta' },
  read: { en: 'Text to read', 'pt-br': 'Texto para ler' },
  written: { en: 'Text written', 'pt-br': 'Texto escrito' },
  price: { en: 'Price', 'pt-br': 'Preço' },
}

/** Said under the name of a measure whose numbers have a unit of their own. */
export const UNITS: Partial<Record<MeasureId, Words>> = {
  factsRead: { en: 'of those the job needs', 'pt-br': 'dos que a tarefa precisa' },
  factsAnswer: { en: 'of those a full answer holds', 'pt-br': 'dos que a resposta completa tem' },
  read: { en: 'in tokens, pieces of words', 'pt-br': 'em tokens, pedaços de palavra' },
  written: { en: 'in tokens, pieces of words', 'pt-br': 'em tokens, pedaços de palavra' },
  reasoned: { en: 'in tokens, pieces of words', 'pt-br': 'em tokens, pedaços de palavra' },
}

/** Why a measure, or a run of measures that stand together, has no number. */
export function reasonOf(language: LanguageId, why: Missing, ids: MeasureId[]): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  if (why === 'busy')
    return t(
      'The computer was busy, so this time was not kept.',
      'O computador estava ocupado, então este tempo não ficou.',
    )
  if (why === 'not recorded') return t('Not recorded in this run.', 'Não foi gravado nesta rodada.')
  if (why === 'not applicable') return t('Does not apply here.', 'Não se aplica aqui.')
  if (ids.includes('price')) return t('Nothing written or paid.', 'Nada escrito nem pago.')
  return ids.includes('total')
    ? t('No AI ran: no answer, speed or reasoning.', 'Nenhuma IA rodou: sem resposta nem velocidade.')
    : t('No AI answered.', 'Nenhuma IA respondeu.')
}

export const PHASE_NAMES: Record<Phase, Words> = {
  waiting: { en: 'Waiting for the first piece', 'pt-br': 'Esperando o primeiro pedaço' },
  working: { en: 'Model at work', 'pt-br': 'Modelo trabalhando' },
  tools: { en: 'Tools', 'pt-br': 'Ferramentas' },
  rest: { en: 'The rest', 'pt-br': 'O resto' },
}

export const capital = (text: string): string => text.charAt(0).toUpperCase() + text.slice(1)

/** A time in the unit that reads shortest; from 100 s on a decimal says nothing and breaks the cell. */
export const duration = (language: LanguageId, ms: number): string =>
  ms < 1000 ? `${int(language, ms)} ms` : `${decimal(language, ms / 1000, ms < 99_950 ? 1 : 0)} s`

const whole = (language: LanguageId, value: number): string =>
  Number.isInteger(value) || value >= 100 ? int(language, value) : decimal(language, value, 1)

const money = (language: LanguageId, value: number): string =>
  `${language === 'en' ? '$' : 'US$ '}${decimal(language, value, value < 1 ? 3 : 2)}`

const TIMED = new Set<MeasureId>(['wait', 'total'])

/** The measures that count what passed a check, inside a whole. */
const CHECKED = new Set<MeasureId>(['right', 'factsRead', 'factsAnswer'])

/** One number of a side, with its unit where the name of the measure does not give it. */
export function valueOf(language: LanguageId, id: MeasureId, { value, of }: Taken): string {
  if (CHECKED.has(id) && of === undefined) return `${decimal(language, value, 1)}%`
  if (TIMED.has(id)) return duration(language, value)
  if (id === 'price') return money(language, value)
  const text = whole(language, value)
  if (of === undefined) return text
  return `${text} ${language === 'en' ? 'of' : 'de'} ${whole(language, of)}`
}

/** A part of a number that is said under it: the wrong statements in an answer, or the share from the cache. */
export function partOf(language: LanguageId, id: MeasureId, { part }: Taken): string | undefined {
  if (part === undefined) return undefined
  if (id === 'factsAnswer') {
    const count = whole(language, part)
    return language === 'en'
      ? `${count} wrong ${part === 1 ? 'statement' : 'statements'}`
      : `${count} ${part === 1 ? 'afirmação errada' : 'afirmações erradas'}`
  }
  if (id === 'read')
    return language === 'en' ? `${int(language, part)}% from the cache` : `${int(language, part)}% do cache`
  return undefined
}

/** A percentage without a sign: one decimal only while it says something. */
export const share = (language: LanguageId, value: number): string => {
  const size = Math.abs(value)
  return `${decimal(language, size, size < 10 && !Number.isInteger(Math.round(size * 10) / 10) ? 1 : 0)}%`
}

type Way = [down: Words, up: Words]

const FEWER: Way = [
  { en: 'fewer', 'pt-br': 'a menos' },
  { en: 'more', 'pt-br': 'a mais' },
]

const WAYS: Partial<Record<MeasureId, Way>> = {
  wait: [
    { en: 'shorter', 'pt-br': 'mais curta' },
    { en: 'longer', 'pt-br': 'mais longa' },
  ],
  total: [
    { en: 'faster', 'pt-br': 'mais rápido' },
    { en: 'slower', 'pt-br': 'mais lento' },
  ],
  price: [
    { en: 'cheaper', 'pt-br': 'mais barato' },
    { en: 'more expensive', 'pt-br': 'mais caro' },
  ],
}

const SAME: Words = { en: 'same', 'pt-br': 'igual' }

const POINTS: Words = { en: 'points', 'pt-br': 'pontos' }

/** How far the side with the tool is from the other one, in words that say which way. */
export function differenceOf(language: LanguageId, { id, sides: [without, own], mark }: Filled): string {
  if (mark === 'same') return SAME[language]
  const gap = own.value - without.value
  const [down, up] = WAYS[id] ?? FEWER
  const way = (gap < 0 ? down : up)[language]
  const size = Math.abs(gap)
  if (id === 'read' || id === 'written' || id === 'price')
    return `${share(language, (100 * gap) / (without.value || 1))} ${way}`
  if (TIMED.has(id)) return `${duration(language, size)} ${way}`
  if (CHECKED.has(id) && without.of === undefined)
    return `${decimal(language, size, 1)} ${POINTS[language]} ${way}`
  return `${whole(language, size)} ${way}`
}

const JUDGED: Record<'better' | 'worse' | 'chance' | 'silent', Words> = {
  better: { en: 'better', 'pt-br': 'melhor' },
  worse: { en: 'worse', 'pt-br': 'pior' },
  chance: { en: 'may be chance', 'pt-br': 'pode ser acaso' },
  silent: { en: 'no verdict', 'pt-br': 'sem veredito' },
}

/** The word under a difference, so that its colour never stands alone and no word is never read as proven. */
export function judgementOf(language: LanguageId, { mark, proven, unasked }: Filled): string | undefined {
  if (mark === 'same') return undefined
  return JUDGED[proven ? mark : unasked ? 'silent' : 'chance'][language]
}

/** Whether a tool pays off; what stands beside a yes with a catch is a badge of its own. */
const PAYS: Record<'good' | 'bad' | 'even', Words> = {
  good: { en: 'Yes', 'pt-br': 'Sim' },
  bad: { en: 'No', 'pt-br': 'Não' },
  even: { en: 'Not proven', 'pt-br': 'Não comprovado' },
}

const FACTS: Words = { en: 'facts', 'pt-br': 'fatos' }

/** The work got worse beyond chance, or it did and the test cannot tell whether that is chance. */
const FAILING: Words = { en: 'more jobs fail', 'pt-br': 'mais tarefas falham' }
const FEWER_RIGHT: Words = { en: 'fewer jobs came out right', 'pt-br': 'menos tarefas deram certo' }

/** A loss in words: inside a sentence and in a short list; `mild` when almost all is still there. */
export type Lossy = { said: string; short: string; mild: boolean }

export function lossWords(language: LanguageId, fraction: number, kept: string): Lossy {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const loss = lossOf(fraction)
  const both = (said: string, short: string = said): Lossy => ({
    said,
    short,
    mild: loss.size === 'none' || loss.size === 'little',
  })
  if (loss.size === 'none') return both(t('nothing is lost', 'nada se perde'))
  if (loss.size === 'little')
    return both(
      t(`almost all ${kept} stay`, `quase não há perda de ${kept}`),
      t(`almost all ${kept} stay`, `quase sem perda de ${kept}`),
    )
  if (loss.size === 'some')
    return both(
      t(`some ${kept} are lost`, `há alguma perda de ${kept}`),
      t(`loses some ${kept}`, `alguma perda de ${kept}`),
    )
  if (loss.size === 'all')
    return both(
      t(`almost all ${kept} are lost`, `quase nada sobra de ${kept}`),
      t(`loses almost all ${kept}`, `perde quase tudo de ${kept}`),
    )
  const { part, of } = loss
  return both(
    t(
      `${part} in ${of} ${kept} are lost`,
      `${part} em cada ${of} ${kept} ${part === 1 ? 'se perde' : 'se perdem'}`,
    ),
    t(`loses ${part} in ${of} ${kept}`, `perde ${part} em cada ${of} ${kept}`),
  )
}

/** What a whole job lost: also where every counted fact is still there and something that has no count is not. */
function goneWords(language: LanguageId, fraction: number): string {
  if (lossOf(fraction).size !== 'none') return lossWords(language, fraction, FACTS[language]).said
  return language === 'en' ? 'something in the text is lost' : 'algo do texto se perde'
}

/** A change too small for a colour is also called almost none, whatever the verdict says. */
export const isSmall = ({ change }: Answer): boolean => isSlight(change)

const ALMOST: Words = { en: 'Almost no change', 'pt-br': 'Quase nada muda' }

const NO_SAVING: Words = { en: 'No clear saving so far', 'pt-br': 'Sem economia clara até agora' }

const NO_DIFFERENCE: Words = { en: 'No clear difference so far', 'pt-br': 'Sem diferença clara até agora' }

/** A first part of a recording that proves nothing, or almost nothing: the answer is not in yet. */
export const isOpen = (answer: Answer): boolean =>
  answer.early !== undefined && toneOf(answer).tone === 'even'

/** What a first part says so far: that no saving is clear, or no difference where the question is no price. */
const openWords = ({ main }: Answer): Words => (main === 'price' ? NO_SAVING : NO_DIFFERENCE)

const LOSSY: Words = { en: 'Saves, but loses something', 'pt-br': 'Economiza, mas perde algo' }

/** The words above the number: the verdict, what is known so far, or that the number is too small. */
export function headlineOf(answer: Answer): Words {
  const { tone, lossy } = toneOf(answer)
  if (tone === 'good' || tone === 'bad') return PAYS[tone]
  if (lossy) return LOSSY
  return isOpen(answer) ? openWords(answer) : isSmall(answer) ? ALMOST : PAYS.even
}

/** The same words with the catch behind a yes, where no badge can stand beside it. */
export function answerWords(answer: Answer): Words {
  const said = headlineOf(answer)
  if (!toneOf(answer).catch) return said
  return { en: `${said.en}, ${WITH_CATCH.en}`, 'pt-br': `${said['pt-br']}, ${WITH_CATCH['pt-br']}` }
}

/** How much of a test is recorded, for the ring of a state that is not clear; a complete one fills it. */
export const shareOf = (language: LanguageId, { early }: Answer): Share =>
  early ? { part: early.pairs / early.of, said: recordedWords(language, early) } : { part: 1 }

/** The answer in one sentence: `before` the number, the number itself, what follows it and the bad news in it. */
export type Said = { before: string; figure: string; after: string; bad?: string }

const JOB_WAYS: Record<'down' | 'up', Words> = {
  down: { en: 'cheaper', 'pt-br': 'mais barata' },
  up: { en: 'more expensive', 'pt-br': 'mais cara' },
}

/** What a page says when the numbers on it and the case by case comparison disagree. */
export const CONFLICTS: Record<Conflict, Words> = {
  direction: { en: 'case by case it goes the other way', 'pt-br': 'caso a caso vai no sentido contrário' },
  verdict: { en: 'case by case it is not clear', 'pt-br': 'caso a caso não fica claro' },
}

/** The simpler way that a tool has to beat, said after the answer. */
function simplerOf(language: LanguageId, { simpler }: Answer): string {
  if (!simpler) return ''
  const name = SIMPLER[simpler.name.en]?.[language] ?? `“${simpler.name[language]}”`
  if (language === 'en')
    return simpler.more ? ` ${capital(name)} shortens more.` : ` Not proven better than ${name}.`
  return simpler.more ? ` ${capital(name)} encurta mais.` : ` Não está provado que ganha de ${name}.`
}

/** Why a number that is not proven stands beside no verdict, as a clause after a comma. */
const doubtOf = (language: LanguageId, { conflict, mostOnly }: Answer, chance: Words): string => {
  if (conflict) return CONFLICTS[conflict][language]
  return mostOnly ? mostOnlyWords(mostOnly.way, mostOnly.unchanged)[language] : chance[language]
}

/** What became of the work beside a proven change of the price, and the bad news in it. */
function workOf(language: LanguageId, answer: Answer): { rest: string; bad?: string } {
  const { change, failed, fewer, lost, loss = 0, doubt, simpler, onTheseJobs } = answer
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const down = change < 0
  const gone = lost ? goneWords(language, loss) : undefined
  const bad = failed ? FAILING[language] : fewer && down ? FEWER_RIGHT[language] : gone
  if (bad) return { rest: t(`, but ${bad}.`, `, mas ${bad}.`), bad }
  if (!down) return { rest: '.' }
  if (doubt) return { rest: t(', but more jobs may fail.', ', mas pode haver mais falhas.') }
  if (simpler) return { rest: '.' }
  return {
    rest: onTheseJobs
      ? t(', and these jobs still pass.', ', e estas tarefas continuam passando.')
      : t(' and still passes.', ' e continua passando.'),
  }
}

/** What a test answers, with its one number and what gets lost. */
export function sentenceOf(language: LanguageId, answer: Answer, kept: string): Said {
  const { main, change, proven, failed, lost, loss = 0 } = answer
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const figure = share(language, change)
  const down = change < 0
  if (main === 'price') {
    const way = JOB_WAYS[down ? 'down' : 'up'][language]
    if (answer.waiting)
      return {
        before: '',
        figure,
        after: t(
          ' cheaper, but it is too early to say whether the work stays as good.',
          ' mais barato, mas é cedo para dizer se o trabalho segue igual.',
        ),
      }
    if (!proven) {
      const why = doubtOf(language, answer, { en: 'that may be chance', 'pt-br': 'pode ser acaso' })
      const and = failed ? FAILING[language] : undefined
      const more = and ? t(`, and ${and}`, `, e ${and}`) : ''
      return {
        before: t('Each job is ', 'Cada tarefa fica '),
        figure,
        after: answer.mostOnly
          ? ` ${way}. ${capital(why)}${more}.`
          : t(` ${way}, but ${why}${more}.`, ` ${way}, mas ${why}${more}.`),
        ...(and && { bad: and }),
      }
    }
    const { rest, bad } = workOf(language, answer)
    return {
      before: t('Each job is ', 'Cada tarefa fica '),
      figure,
      after: ` ${way}${rest}${simplerOf(language, answer)}`,
      ...(bad && { bad }),
    }
  }
  const way = down ? t('less to read', 'menos para ler') : t('more to read', 'mais para ler')
  const gone = lossWords(language, loss, kept)
  const bad = lost && !gone.mild ? gone.said : undefined
  if (!proven) {
    const why = doubtOf(language, answer, { en: 'that may be chance', 'pt-br': 'pode ser acaso' })
    const and = lost ? t(`, and ${gone.said}`, `, e ${gone.said}`) : ''
    const after = answer.mostOnly
      ? ` ${way}. ${capital(why)}${and}.`
      : t(` ${way}, but ${why}${and}.`, ` ${way}, mas ${why}${and}.`)
    return { before: '', figure, after, ...(bad && { bad }) }
  }
  const against = down && !isSmall(answer) && !gone.mild
  const rest = lost
    ? t(`, ${against ? 'but' : 'and'} ${gone.said}.`, `, ${against ? 'mas' : 'e'} ${gone.said}.`)
    : t(' and nothing is lost.', ' e nada se perde.')
  return { before: '', figure, after: ` ${way}${rest}${simplerOf(language, answer)}`, ...(bad && { bad }) }
}

/** What has to be said beside the number of an answer: the doubt, the loss and the simpler way. */
export function notesOf(
  language: LanguageId,
  answer: Answer,
  kept: string,
): { notes: string[]; bad?: string } {
  const { main, change, proven, failed, fewer, lost, loss = 0, doubt, simpler, onTheseJobs } = answer
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const name = simpler && (SIMPLER[simpler.name.en]?.[language] ?? `“${simpler.name[language]}”`)
  const chance = doubtOf(language, answer, { en: 'may be chance', 'pt-br': 'pode ser acaso' })
  const nothing = onTheseJobs
    ? t('nothing lost on these jobs', 'nada se perde nestas tarefas')
    : t('nothing lost', 'nada se perde')
  const gone = lossWords(language, loss, main === 'price' ? FACTS[language] : kept)
  const failing = failed
    ? FAILING[language]
    : fewer && proven && change < 0
      ? FEWER_RIGHT[language]
      : undefined
  const bad = failing ?? (lost && !gone.mild ? gone.short : undefined)
  const notes = [
    !proven && chance,
    answer.waiting && t('too early to say about quality', 'cedo para falar da qualidade'),
    failing,
    !failed && lost && gone.short,
    !lost && name && simpler.more && t(`${name} shortens more`, `${name} encurta mais`),
    !lost && name && !simpler.more && t(`not proven better than ${name}`, `sem prova de ganhar de ${name}`),
    proven && change < 0 && !doubt && !simpler && nothing,
  ].filter((note): note is string => Boolean(note))
  return { notes, ...(bad && { bad }) }
}

/** The answer as one short line, for a list; the page of the tool gives the rest. */
export function shortOf(language: LanguageId, answer: Answer, kept: string): Said {
  const { main, change } = answer
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const down = change < 0
  const way =
    main === 'price'
      ? JOB_WAYS[down ? 'down' : 'up'][language]
      : down
        ? t('less to read', 'menos para ler')
        : t('more to read', 'mais para ler')
  const { notes, bad } = notesOf(language, answer, kept)
  return {
    before: main === 'price' ? t('Each job ', 'Cada tarefa ') : '',
    figure: share(language, change),
    after: ` ${[way, ...notes].join(', ')}.`,
    ...(bad && { bad }),
  }
}

export const sentence = ({ before, figure, after }: Said): string => capital(`${before}${figure}${after}`)
