import type { Tone } from '../../../src/data/tone.ts'
import type { Words } from '../../../src/data/status.ts'
import { decimal, int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { openingLines, openingOf, rangeOf, share } from '../score/words.ts'
import type { Cell, Five, FiveId, State, Verdict } from './numbers.ts'

type Say = (en: string, pt: string) => string

const sayIn =
  (language: LanguageId): Say =>
  (en, pt) =>
    language === 'en' ? en : pt

export const NAMES: Record<FiveId, Words> = {
  price: { en: 'Price', 'pt-br': 'Preço' },
  wait: { en: 'Wait', 'pt-br': 'Espera' },
  reasoned: { en: 'Reasoning', 'pt-br': 'Raciocínio' },
  read: { en: 'Text read', 'pt-br': 'Texto lido' },
  written: { en: 'Text written', 'pt-br': 'Texto escrito' },
  right: { en: 'Right answers', 'pt-br': 'Respostas certas' },
  factsRead: { en: 'Facts kept', 'pt-br': 'Fatos mantidos' },
}

/** Without an AI the text is only as long as it is, and nobody reads it. */
const LENGTH: Words = { en: 'Length of the text', 'pt-br': 'Tamanho do texto' }

/** What a number is called, where its test or its strip has a word of its own. */
export const nameOf = ({ cells, right }: Five, { id }: Pick<Cell, 'id'>): Words => {
  if (id === 'right' && right) return right
  return id === 'read' && !cells.some((cell) => cell.id === 'price') ? LENGTH : NAMES[id]
}

/** What a number counts, where its name does not say it. */
export const UNITS: Partial<Record<FiveId, Words>> = {
  price: { en: 'of one job', 'pt-br': 'de uma tarefa' },
  wait: { en: 'for Claude, in one job', 'pt-br': 'pelo Claude, numa tarefa' },
  reasoned: {
    en: 'in tokens: its time cannot be told apart',
    'pt-br': 'em tokens: o tempo não dá para separar',
  },
  read: { en: 'in tokens', 'pt-br': 'em tokens' },
  written: { en: 'in tokens', 'pt-br': 'em tokens' },
  right: { en: 'of all jobs', 'pt-br': 'de todas as tarefas' },
}

export const TONES: Record<State, Tone> = {
  better: 'good',
  worse: 'bad',
  held: 'none',
  slight: 'even',
  doubt: 'even',
  open: 'even',
  missing: 'none',
}

export const STATES: Record<State, Words> = {
  better: { en: 'proven', 'pt-br': 'comprovado' },
  worse: { en: 'proven', 'pt-br': 'comprovado' },
  held: { en: 'stays as good', 'pt-br': 'continua tão bom' },
  slight: { en: 'almost no change', 'pt-br': 'quase nada muda' },
  doubt: { en: 'counts for nothing yet', 'pt-br': 'ainda não conta' },
  open: { en: 'not clear', 'pt-br': 'não é claro' },
  missing: { en: 'not measured', 'pt-br': 'não medido' },
}

export const VERDICT_TONES: Record<Verdict, Tone> = {
  with: 'good',
  without: 'bad',
  lossy: 'even',
  open: 'even',
}

export function verdictWords(
  language: LanguageId,
  { verdict, label }: Pick<Five, 'verdict' | 'label'>,
  name: string,
): string {
  const t = sayIn(language)
  if (verdict === 'with') return t(`Better with ${name}`, `Melhor com ${name}`)
  if (verdict === 'without') return t(`Better without ${name}`, `Melhor sem ${name}`)
  if (verdict === 'lossy') return t('Saves, but loses something', 'Economiza, mas perde algo')
  return label?.[language] ?? t('No clear winner', 'Sem vencedor claro')
}

/** What stands under a number: its state in a word, or its range where nothing is clear and there is one. */
export const besideWords = (language: LanguageId, cell: Cell): string | undefined =>
  cell.state === 'open' ? (rangeOf(language, cell) ?? STATES.open[language]) : STATES[cell.state][language]

const COUNTED = new Set<FiveId>(['right', 'factsRead'])

const isCount = ({ id, sides }: Cell): boolean => COUNTED.has(id) && sides?.[0].of === sides?.[1].of

/** How far the side with the tool is from nothing installed, in the fewest words. */
export function movedWords(language: LanguageId, cell: Cell): string | undefined {
  const t = sayIn(language)
  const { change } = cell
  if (change === undefined) return undefined
  const size = Math.abs(change)
  if (isCount(cell)) {
    if (size === 0) return t('the same', 'igual')
    const count = Number.isInteger(size) ? int(language, size) : decimal(language, size, 1)
    return `${count} ${change < 0 ? t('fewer', 'a menos') : t('more', 'a mais')}`
  }
  if (size < 0.05) return t('the same', 'igual')
  const much = cell.typical ? `${decimal(language, size, 1)}%` : share(language, size)
  return `${much} ${change < 0 ? t('less', 'menos') : t('more', 'mais')}`
}

const small = (text: string): string => text.charAt(0).toLowerCase() + text.slice(1)

/** One proven change as a part of a sentence. Without an AI nobody reads: there is only a shorter text. */
function phraseOf(language: LanguageId, cell: Cell, { cells, many, right }: Five): string {
  const t = sayIn(language)
  const moved = movedWords(language, cell) ?? ''
  if (cell.id === 'right') {
    const jobs = many?.[language] ?? t('jobs', 'tarefas')
    const [size = '', ...way] = moved.split(' ')
    if (right)
      return isCount(cell)
        ? t(`there are ${moved} ${small(right.en)}`, `há ${size} ${small(right['pt-br'])} ${way.join(' ')}`)
        : t(`there are ${moved} ${small(right.en)}`, `há ${moved} ${small(right['pt-br'])}`)
    return isCount(cell)
      ? t(`${moved} ${jobs} come out right`, `o Claude acerta ${size} ${jobs} ${way.join(' ')}`)
      : t(`${moved} ${jobs} come out right`, `o Claude acerta ${moved} ${jobs}`)
  }
  if (cell.id === 'factsRead') {
    const [size = ''] = moved.split(' ')
    const facts = many?.[language] ?? t('facts', 'fatos')
    return t(`${size} ${facts} are gone`, `somem ${size} ${facts}`)
  }
  const jobs = cells.some(({ id }) => id === 'price')
  const said: Record<Exclude<FiveId, 'right' | 'factsRead'>, string> = {
    price: t(`a job costs ${moved}`, `cada tarefa custa ${moved}`),
    wait: t(`you wait ${moved}`, `você espera ${moved}`),
    reasoned: t(`Claude reasons ${moved}`, `o Claude raciocina ${moved}`),
    read: jobs
      ? t(`Claude reads ${moved}`, `o Claude lê ${moved}`)
      : t(`there is ${moved} to read`, `há ${moved} para ler`),
    written: t(`Claude writes ${moved}`, `o Claude escreve ${moved}`),
  }
  return said[cell.id]
}

const joined = (language: LanguageId, parts: string[]): string =>
  parts.length < 2
    ? (parts[0] ?? '')
    : `${parts.slice(0, -1).join(', ')} ${sayIn(language)('and', 'e')} ${parts.at(-1)}`

/** What became of the work, where that is proven and no part of the sentence before. */
function keptOf(language: LanguageId, { cells, verdict, right }: Five): string[] {
  const t = sayIn(language)
  if (verdict === 'lossy') return [t('But the text loses something.', 'Mas o texto perde algo.')]
  const work = cells.find(({ id }) => id === 'right' || id === 'factsRead')
  if (verdict !== 'with' || !work || right) return []
  if (work.id === 'right')
    return work.state === 'held'
      ? [t('The right answers stay as good.', 'As respostas certas continuam iguais.')]
      : []
  return [
    work.state === 'held'
      ? t('Nothing is lost.', 'Nada se perde.')
      : t('Almost nothing is lost.', 'Quase nada se perde.'),
  ]
}

/** A gain that does not count, because the work beside it is worse or may be. */
function doubtOf(language: LanguageId, five: Five, doubts: Cell[]): string[] {
  const t = sayIn(language)
  if (doubts.length === 0) return []
  const gains = joined(
    language,
    doubts.map((cell) => phraseOf(language, cell, five)),
  )
  if (five.verdict === 'without') return [t(`It does not count that ${gains}.`, `Não conta que ${gains}.`)]
  return [
    t(
      `That ${gains} counts only once the right answers are proven to stay as good.`,
      `Que ${gains} só conta quando estiver comprovado que as respostas certas não pioram.`,
    ),
  ]
}

/** The answer that the numbers give together: only what is proven, then what leans one way, then the rest by name. */
export function sentencesOf(language: LanguageId, five: Five, name: string): string[] {
  const t = sayIn(language)
  const { cells, verdict, rival } = five
  const of = (state: State): Cell[] => cells.filter((cell) => cell.state === state && !cell.leans)
  const phrases = (state: State): string =>
    joined(
      language,
      of(state).map((cell) => phraseOf(language, cell, five)),
    )
  const named = (state: State): string =>
    joined(
      language,
      of(state).map((cell) => small(nameOf(five, cell)[language])),
    )
  const [gains, costs] = [phrases('better'), phrases('worse')]
  const lead = (said: string): string => t(`With ${name}, ${said}.`, `Com ${name}, ${said}.`)
  const [start, then] = verdict === 'without' ? [costs, gains] : [gains, costs]
  const link = verdict === 'without' ? t('In return,', 'Em troca,') : t('The cost:', 'O custo:')
  const list = (state: State, words: string): string[] =>
    of(state).length > 0 ? [`${words}: ${named(state)}.`] : []
  const leans = start ? undefined : cells.find((cell) => cell.leans)
  return [
    ...(start ? [lead(start)] : []),
    ...(then ? [start ? `${link} ${then}.` : lead(then)] : []),
    ...keptOf(language, five),
    ...doubtOf(language, five, of('doubt')),
    ...(rival
      ? [
          t(
            `So far it does not clearly beat ${rival.en}.`,
            `Até agora não ganha com clareza d${rival['pt-br']}.`,
          ),
        ]
      : []),
    ...(verdict === 'open' ? list('slight', t('Almost no change', 'Quase nada muda')) : []),
    ...(leans
      ? [
          `${lead(phraseOf(language, leans, five)).slice(0, -1)}${t(
            ' in this test, but more tests are needed to be sure.',
            ' neste teste, mas faltam testes para ter certeza.',
          )}`,
        ]
      : []),
    ...openingLines(
      language,
      cells
        .filter((cell) => cell.state === 'open' && cell !== leans)
        .map((cell) => ({
          opening: cell.leans ? 'leans' : openingOf(cell),
          name: small(nameOf(five, cell)[language]),
        })),
      (names) => joined(language, names),
    ),
    ...list('missing', t('Not measured', 'Não medido')),
  ]
}
