import type {
  Answer,
  Conflict,
  Filled,
  MeasureId,
  Missing,
  Phase,
  Taken,
} from '../../../src/data/scorecard.ts'
import type { Share } from '../../figures/state.tsx'
import { mostOnlyWords } from '../../../src/data/answers.ts'
import { isSlight } from '../../../src/data/duel.ts'
import { excludedOf } from '../../../src/data/excluded.ts'
import { recordedWords } from '../../../src/data/first-part.ts'
import { lossOf } from '../../../src/data/loss.ts'
import { isOneSided, leanOf, situationOf, type Situation } from '../../../src/data/situation.ts'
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

/** What stands beside a measure whose change is not proven and that has no range. */
export const UNCLEAR: Words = { en: 'not clear', 'pt-br': 'não é claro' }

const JUDGED: Record<'better' | 'worse' | 'open' | 'counted', Words> = {
  better: { en: 'better', 'pt-br': 'melhor' },
  worse: { en: 'worse', 'pt-br': 'pior' },
  open: UNCLEAR,
  counted: { en: 'only counted', 'pt-br': 'só contado' },
}

/** A percentage with its sign, as short as it can be said. */
export const signed = (language: LanguageId, value: number): string =>
  Math.abs(value) < 0.05 ? '0%' : `${value < 0 ? '\u2212' : '+'}${share(language, value)}`

/** Two ends as plain numbers, such as "−4.6% to +2.3%"; nothing where there are too few examples for them. */
export function betweenOf(language: LanguageId, ends: [number, number] | undefined): string | undefined {
  if (!ends) return undefined
  const [low, high] = ends.map((end) => signed(language, end))
  return `${low} ${language === 'en' ? 'to' : 'a'} ${high}`
}

/** Where one measure probably lies, as two plain numbers: of a typical job, or in points for what came out right. */
export function rangeOf(
  language: LanguageId,
  { points, compared }: Pick<Filled, 'points' | 'compared'>,
): string | undefined {
  const ends = betweenOf(language, points ?? compared?.interval)
  return points ? `${ends?.replaceAll('%', '')} ${POINTS[language]}` : ends
}

/**
 * Why a number proves nothing: its range holds less and more, it leans one way by the rule of a whole result, the
 * test only counted it, or there are too few tests.
 */
export type Opening = 'range' | 'leans' | 'counted' | 'few'

type Opened = Pick<Filled, 'points' | 'compared' | 'unasked'> & { sides?: Filled['sides'] }

export function openingOf({ points, compared, unasked, sides }: Opened): Opening {
  if (unasked) return 'counted'
  const range = points ?? compared?.interval
  if (!range) return 'few'
  const [before = 0, after = 0] = (sides ?? []).map(({ value, of }) => value / (of ?? 1))
  const change = before ? 100 * (after / before - 1) : 0
  return !isSlight(change) && isOneSided(range, change) ? 'leans' : 'range'
}

const OPENINGS: [Opening, Words][] = [
  ['leans', { en: 'Leans one way, more tests needed', 'pt-br': 'Pende para um lado, faltam testes' }],
  ['range', { en: 'No clear difference', 'pt-br': 'Sem diferença clara' }],
  ['few', { en: 'Too few tests to say', 'pt-br': 'Poucos testes para dizer' }],
  ['counted', { en: 'Only counted', 'pt-br': 'Só contado' }],
]

/** The measures that prove nothing, each named once behind its reason. */
export const openingLines = (
  language: LanguageId,
  named: { opening: Opening; name: string }[],
  joined: (names: string[]) => string = (names) => names.join(', '),
): string[] =>
  OPENINGS.flatMap(([opening, words]) => {
    const names = named.filter((one) => one.opening === opening).map(({ name }) => name)
    return names.length > 0 ? [`${words[language]}: ${joined(names)}.`] : []
  })

/** What a number without a range means, said once for a whole table. */
export const NO_RANGE: Words = {
  en: 'No range: there are too few examples for one, or the test only counted this number.',
  'pt-br': 'Sem faixa: há poucos exemplos para uma, ou o teste só contou este número.',
}

/** What the mark beside a number means where a table shows two sides, said once for all of it. */
export const NO_SIDE: Words = {
  en: '* No side is clearly better, or the test only counted this number.',
  'pt-br': '* Nenhum lado é claramente melhor, ou o teste só contou este número.',
}

/** Whether a difference needs the note about a missing range. */
export const isBare = (row: Filled): boolean =>
  !row.proven && row.mark !== 'same' && ['counted', 'few'].includes(openingOf(row))

/** The word under a difference, so that its colour never stands alone; one that is not proven has its range. */
export function judgementOf(language: LanguageId, row: Filled): string | undefined {
  const { mark, proven, unasked } = row
  if (mark === 'same') return undefined
  if (proven) return JUDGED[mark][language]
  return unasked ? JUDGED.counted[language] : (rangeOf(language, row) ?? JUDGED.open[language])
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

/** A first part of a recording that proves nothing, or almost nothing: the answer is not in yet. */
export const isOpen = (answer: Answer): boolean =>
  answer.early !== undefined && toneOf(answer).tone === 'even'

const NO: Words = { en: 'No', 'pt-br': 'Não' }

/** What each situation is called: the result itself, and never only that it has no proof. */
export const LABELS: Record<Situation, Words> = {
  saves: { en: 'Yes', 'pt-br': 'Sim' },
  'saves, work open': {
    en: 'Saves, but may make more mistakes',
    'pt-br': 'Economiza, mas pode errar mais',
  },
  'saves, loses': { en: 'Saves, but loses something', 'pt-br': 'Economiza, mas perde algo' },
  'shorter, whole job open': {
    en: 'Shorter output, whole job not tested yet',
    'pt-br': 'Saída mais curta, tarefa inteira ainda sem teste',
  },
  'probably saves': { en: 'Probably saves', 'pt-br': 'Provavelmente economiza' },
  'almost no change': { en: 'Almost no change', 'pt-br': 'Quase nada muda' },
  'no clear difference': { en: 'No clear difference', 'pt-br': 'Sem diferença clara' },
  'too few': { en: 'Too few tests to say', 'pt-br': 'Poucos testes para dizer' },
  'first part': { en: 'No clear saving so far', 'pt-br': 'Sem economia clara até agora' },
  'probably costs more': { en: 'Probably costs more', 'pt-br': 'Provavelmente custa mais' },
  'costs more': NO,
  'work got worse': NO,
}

/** The same where the question is the length of a text and not a price. */
const OF_TEXTS: Partial<Record<Situation, Words>> = {
  'probably saves': { en: 'Probably shorter', 'pt-br': 'Provavelmente encurta' },
  'probably costs more': { en: 'Probably longer', 'pt-br': 'Provavelmente alonga' },
  'first part': { en: 'No clear difference so far', 'pt-br': 'Sem diferença clara até agora' },
}

/** The words above the number: what came out, in the one label of its situation. */
export function headlineOf(answer: Answer): Words {
  const situation = situationOf(answer)
  return (answer.main === 'read' && OF_TEXTS[situation]) || LABELS[situation]
}

/** The same words with the catch behind a yes, where no badge can stand beside it. */
export function answerWords(answer: Answer): Words {
  const said = headlineOf(answer)
  if (!toneOf(answer).catch || situationOf(answer) === 'saves, work open') return said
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
  if (language === 'en') return ` ${capital(name)} ${simpler.more ? 'shortens more' : 'may do as well'}.`
  return ` ${capital(name)} ${simpler.more ? 'encurta mais' : 'pode bastar'}.`
}

const HERE: Words = { en: ' in this test', 'pt-br': ' neste teste' }

/** Said of a result that leans to one side: what it needs, and no word about luck. */
const MORE_TESTS: Words = {
  en: 'more tests are needed to be sure',
  'pt-br': 'faltam testes para ter certeza',
}

const SO_FEW: Record<Answer['main'], Words> = {
  price: {
    en: 'with so few jobs that may be chance',
    'pt-br': 'com tão poucas tarefas isso pode ser acaso',
  },
  read: {
    en: 'with so few examples that may be chance',
    'pt-br': 'com tão poucos exemplos isso pode ser acaso',
  },
}

/** A whole test in which almost nothing moved needs no word about luck: the label says it. */
const isStill = (answer: Answer): boolean =>
  isSmall(answer) &&
  !(answer.few || answer.early || answer.conflict || answer.mostOnly || answer.failed || answer.lost)

/** Why a number that is not proven stands beside no verdict, as a clause after a comma. */
const doubtOf = (language: LanguageId, answer: Answer, chance: Words): string => {
  const { conflict, mostOnly, few, main } = answer
  if (few) return SO_FEW[main][language]
  if (leanOf(answer)) return MORE_TESTS[language]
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

/** How many came out right with the tool and without it, beside a saving that they put in doubt. */
export const againstWords = (language: LanguageId, own: number, without: number): string =>
  language === 'en'
    ? `but ${int(language, own)} right against ${int(language, without)}`
    : `mas ${int(language, own)} certas contra ${int(language, without)}`

/** Why a result has another colour than its number alone would have, for the place right beside it. */
export function whyOf(
  language: LanguageId,
  answer: Answer,
  right?: { without: number; own: number },
): string | undefined {
  const { change, proven, failed, fewer, lost, loss = 0 } = answer
  const { tone, catch: caught } = toneOf(answer)
  if (tone === 'good') return caught ? WITH_CATCH[language] : undefined
  if (tone === 'bad' && proven && change > 0) return undefined
  if (right && right.own < right.without) return againstWords(language, right.own, right.without)
  if (failed) return FAILING[language]
  if (fewer) return FEWER_RIGHT[language]
  return lost ? goneWords(language, loss) : headlineOf(answer)[language].toLowerCase()
}

/** Said beside a number that is not proven. */
export const MAY_BE_CHANCE: Words = { en: 'may be chance', 'pt-br': 'pode ser acaso' }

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
    if (!proven && isStill(answer))
      return {
        before: t('Each job is ', 'Cada tarefa fica '),
        figure,
        after: ` ${JOB_WAYS[down ? 'down' : 'up'][language]}.`,
      }
    if (!proven) {
      const why = doubtOf(language, answer, { en: 'that may be chance', 'pt-br': 'pode ser acaso' })
      const and = failed ? FAILING[language] : undefined
      const more = and ? t(`, and ${and}`, `, e ${and}`) : ''
      const here = leanOf(answer) ? HERE[language] : ''
      return {
        before: t('Each job is ', 'Cada tarefa fica '),
        figure,
        after:
          answer.mostOnly && !here
            ? ` ${way}. ${capital(why)}${more}.`
            : t(` ${way}${here}, but ${why}${more}.`, ` ${way}${here}, mas ${why}${more}.`),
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
  if (!proven && isStill(answer)) return { before: '', figure, after: ` ${way}.` }
  if (!proven) {
    const why = doubtOf(language, answer, { en: 'that may be chance', 'pt-br': 'pode ser acaso' })
    const and = lost ? t(`, and ${gone.said}`, `, e ${gone.said}`) : ''
    const here = leanOf(answer) ? HERE[language] : ''
    const after =
      answer.mostOnly && !here
        ? ` ${way}. ${capital(why)}${and}.`
        : t(` ${way}${here}, but ${why}${and}.`, ` ${way}${here}, mas ${why}${and}.`)
    return { before: '', figure, after, ...(bad && { bad }) }
  }
  const against = down && !isSmall(answer) && !gone.mild
  const rest = lost
    ? t(`, ${against ? 'but' : 'and'} ${gone.said}.`, `, ${against ? 'mas' : 'e'} ${gone.said}.`)
    : t(' and nothing is lost.', ' e nada se perde.')
  return { before: '', figure, after: ` ${way}${rest}${simplerOf(language, answer)}`, ...(bad && { bad }) }
}

type End = 'less' | 'more'

const LIMITS: Record<Answer['main'], Record<End, (size: string) => Words>> = {
  price: {
    less: (size) => ({ en: `no saving above ${size}`, 'pt-br': `nenhuma economia acima de ${size}` }),
    more: (size) => ({ en: `no extra cost above ${size}`, 'pt-br': `nenhum custo extra acima de ${size}` }),
  },
  read: {
    less: (size) => ({ en: `not more than ${size} shorter`, 'pt-br': `no máximo ${size} menor` }),
    more: (size) => ({ en: `not more than ${size} longer`, 'pt-br': `no máximo ${size} maior` }),
  },
}

/** What a test without a verdict rules out for a typical example, the saving first, each as a part of a sentence; `only` one way. */
export function limitsOf(language: LanguageId, answer: Answer, only?: End): string[] {
  const excluded = excludedOf(answer) ?? {}
  return (['less', 'more'] as const).flatMap((way) => {
    const size = only && way !== only ? undefined : excluded[way]
    return size === undefined ? [] : [LIMITS[answer.main][way](share(language, size))[language]]
  })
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
  const chance = doubtOf(language, answer, MAY_BE_CHANCE)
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
    !proven && !isStill(answer) && chance,
    limitsOf(language, answer, change < 0 ? 'less' : 'more')[0],
    answer.waiting && t('too early to say about quality', 'cedo para falar da qualidade'),
    failing,
    !failed && lost && gone.short,
    !lost && name && simpler.more && t(`${name} shortens more`, `${name} encurta mais`),
    !lost && name && !simpler.more && t(`${name} may do as well`, `${name} pode bastar`),
    proven && change < 0 && !doubt && !simpler && nothing,
  ].filter((note) => typeof note === 'string')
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
