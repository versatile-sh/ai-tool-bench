import { isSlight } from '../../../src/data/duel.ts'
import { recordedWords } from '../../../src/data/first-part.ts'
import type { Answer, Filled } from '../../../src/data/scorecard.ts'
import type { Words } from '../../../src/data/status.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { toneOf, toneOfRow, type Tone, type Toned } from '../../../src/data/tone.ts'
import { differenceOf, headlineOf, isOpen, isSmall, notesOf, share, valueOf } from '../score/words.ts'

/** The tones that give a tool a place of its own on the ruler: it has a verdict. */
export const hasVerdict = (tone: Tone): boolean => tone === 'good' || tone === 'bad'

/** The number of an answer and which way it goes, such as "19% more expensive". */
export function figureOf(language: LanguageId, { main, change }: Pick<Answer, 'main' | 'change'>): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const down = change < 0
  const way =
    main === 'price'
      ? down
        ? t('cheaper', 'mais barato')
        : t('more expensive', 'mais caro')
      : down
        ? t('less to read', 'menos para ler')
        : t('more to read', 'mais para ler')
  return `${share(language, change)} ${way}`
}

/** A tool that is there for something else than a lower price: what the first page says about that, before the price. */
const FIRST: Record<string, { figure: Words; note: Words }> = {
  'ai-memory': {
    figure: { en: 'better remembering is not proven', 'pt-br': 'lembrar melhor não está comprovado' },
    note: {
      en: 'Not proven that it remembers better: 20 of 20, the memory of Claude Code 15 of 20, only 4 projects',
      'pt-br':
        'Não está comprovado que lembra melhor: 20 de 20, a memória do Claude Code 15 de 20, só 4 projetos',
    },
  },
}

/** A headline in three parts, the middle one under the highlighter. */
export type Headline = { before: string; figure: string; after: string }

/** What the page says in large letters about one tool. */
export function headline(language: LanguageId, tool: string, answer: Answer): Headline {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const lead = t(`With ${tool}, `, `Com ${tool}, `)
  const { tone, lossy } = toneOf(answer)
  const first = FIRST[tool]
  if (first) return { before: lead, figure: first.figure[language], after: '.' }
  if (!hasVerdict(tone) && !lossy) {
    const figure =
      isSmall(answer) && !isOpen(answer)
        ? t('almost nothing changes', 'quase nada muda')
        : t('no clear change yet', 'ainda sem diferença clara')
    return { before: lead, figure, after: '.' }
  }
  const { main, change } = answer
  const after = lossy
    ? t(', and the text loses something.', ', e o texto perde algo.')
    : answer.luck && tone === 'good'
      ? t(', and that could still be luck.', ', e isso ainda pode ser sorte.')
      : '.'
  if (main === 'price') {
    const cheaper = change < 0
    return {
      before: `${lead}${t('a job gets ', 'cada tarefa fica ')}`,
      figure: `${share(language, change)} ${cheaper ? t('cheaper', 'mais barata') : t('more expensive', 'mais cara')}`,
      after,
    }
  }
  return {
    before: `${lead}${t('Claude reads ', 'o Claude lê ')}`,
    figure: `${share(language, change)} ${change < 0 ? t('less', 'menos') : t('more', 'mais')}`,
    after,
  }
}

/** The verdict in the fewest words; a recording that is not far enough says only that. */
export function verdictWord(language: LanguageId, answer: Answer): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const { tone, catch: caught, lossy } = toneOf(answer)
  if (lossy) return headlineOf(answer)[language]
  if (tone === 'bad') return t('Not worth it', 'Não vale a pena')
  if (tone === 'good')
    return caught ? t('Worth it, with a catch', 'Vale a pena, com ressalva') : t('Worth it', 'Vale a pena')
  if (isOpen(answer)) return headlineOf(answer)[language]
  return isSmall(answer) ? t('Almost no change', 'Quase nada muda') : t('Not proven', 'Não comprovado')
}

/** The small line under a headline: the verdict, the number that is no proof yet and what is in the way. */
export function noteOf(language: LanguageId, answer: Answer, kept: string, tool?: string): string {
  const { notes } = notesOf(language, answer, kept)
  const { tone, lossy } = toneOf(answer)
  const unproven = !hasVerdict(tone) && !lossy && !isSmall(answer) && !isOpen(answer)
  const figure = unproven && figureOf(language, answer)
  const all = [figure, ...notes, answer.early && recordedWords(language, answer.early)].filter(Boolean)
  const first = tool && FIRST[tool]
  if (first) return `${first.note[language]}. ${language === 'en' ? 'Price' : 'Preço'}: ${all.join(', ')}.`
  const word = verdictWord(language, answer)
  return all.length > 0 ? `${word}: ${all.join(', ')}.` : `${word}.`
}

/** How many of the tools that save do so with a catch, as the end of the sentence about all of them. */
function caughtWords(language: LanguageId, wins: number, caught: number): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const clean = wins - caught
  if (caught === 0) return '.'
  if (clean > 0)
    return t(
      `, ${clean === 1 ? 'one' : clean} of them without a catch.`,
      `, ${clean === 1 ? 'uma' : clean} delas sem ressalva.`,
    )
  return wins === 1
    ? t(', with a catch.', ', com ressalva.')
    : t(', each with a catch.', ', todas com ressalva.')
}

/** The tools that save only with a text pasted in that loses something, as a sentence behind the one about the rest. */
function onceWords(language: LanguageId, count: number, wins: number): string {
  if (count === 0) return ''
  const more = wins > 0
  if (language === 'en')
    return ` ${count === 1 ? 'One' : count}${more ? ' more' : ''} ${count === 1 ? 'does' : 'do'} so only with pasted text, which loses something.`
  return ` ${more ? 'Mais ' : ''}${count === 1 ? 'uma só economiza' : `${count} só economizam`} com texto colado, que perde algo.`
}

/** What the whole benchmark has to say in one sentence, from how many tools save and how many of them have a catch. */
export function summaryOf(language: LanguageId, tools: (Toned & { once?: unknown })[]): string {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  const all = tools.length
  const good = tools.filter(({ tone }) => tone === 'good')
  const wins = good.length
  if (all === 0)
    return t('The first results are being recorded.', 'Os primeiros resultados estão sendo gravados.')
  const once = onceWords(language, tools.filter((tool) => tool.once).length, wins)
  if (wins === 0) return t('So far, none saves money.', 'Por enquanto, nenhuma economiza.') + once
  const said =
    wins === all
      ? t(`So far, all ${all} save money`, `Por enquanto, todas as ${all} economizam`)
      : wins === 1
        ? t(`So far, one of ${all} saves money`, `Por enquanto, uma de ${all} economiza`)
        : t(`So far, ${wins} of ${all} save money`, `Por enquanto, ${wins} de ${all} economizam`)
  return `${said}${caughtWords(language, wins, good.filter((tool) => tool.catch).length)}${once}`
}

/** Under this change, in per cent or points, a difference that may be chance says nothing. */
const CHANCE = 2

/** A difference that prints as nothing, such as "0.0 more". */
const NOTHING = /^0(?:[.,]0+)?[\s%]/u

/**
 * A difference too small to say anything: two numbers that read alike, one under the site's smallest change, or a
 * small one that may be chance.
 */
export function isTiny(language: LanguageId, { id, sides: [without, own], proven }: Filled): boolean {
  if (valueOf(language, id, without) === valueOf(language, id, own)) return true
  if (NOTHING.test(differenceOf(language, { id, sides: [without, own], mark: 'worse', proven }))) return true
  if (without.of === undefined && without.value === 0) return false
  const change =
    without.of === undefined
      ? 100 * (own.value / without.value - 1)
      : 100 * (own.value / (own.of || 1) - without.value / (without.of || 1))
  return isSlight(change) || (!proven && Math.abs(change) < CHANCE)
}

/** The difference of one measure; tokens are counted whole, as their two numbers are printed. */
function gapOf(language: LanguageId, row: Filled): string {
  if (row.id !== 'reasoned') return differenceOf(language, row)
  const [without, own] = row.sides
  return differenceOf(language, {
    ...row,
    sides: [
      { ...without, value: Math.round(without.value) },
      { ...own, value: Math.round(own.value) },
    ],
  })
}

/** What one measure says: the difference, the colour of its mark and the word beside it. */
export type Judged = { difference: string; tone?: Tone; verdict?: string }

/** One measure of one tool, in the colour that the one rule gives it; a number without a question has none. */
export function judged(language: LanguageId, row: Filled): Judged {
  const t = (en: string, pt: string): string => (language === 'en' ? en : pt)
  if (row.mark === 'same' || isTiny(language, row)) return { difference: t('same', 'igual'), tone: 'even' }
  const difference = gapOf(language, row)
  if (row.unasked) return { difference }
  if (!row.proven) return { difference, tone: 'even', verdict: t('may be chance', 'pode ser acaso') }
  const tone = toneOfRow(row)
  return { difference, tone, verdict: row.mark === 'worse' ? t('worse', 'pior') : t('better', 'melhor') }
}
