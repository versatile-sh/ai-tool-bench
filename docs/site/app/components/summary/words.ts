import { int } from '../../../src/format.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { recordedWords } from '../../../src/data/first-part.ts'
import { jobWords, small } from '../best/words.ts'
import { capital, duration, share, valueOf } from '../score/words.ts'
import type { Advice, Leave, Open, Use } from './advice.ts'

export type Say = (en: string, pt: string) => string

export const sayIn =
  (language: LanguageId): Say =>
  (en, pt) =>
    language === 'en' ? en : pt

/** A change with its sign, as short as it can be said. */
export const signed = (language: LanguageId, change: number): string =>
  Math.abs(change) < 0.05 ? '0%' : `${change < 0 ? '\u2212' : '+'}${share(language, change)}`

/** Which way a price or the length of a text went, for the line under its number. */
export function movedWords(language: LanguageId, whole: boolean, change: number): string {
  const t = sayIn(language)
  if (Math.abs(change) < 0.05) return t('the same', 'igual')
  if (whole) return change < 0 ? t('cheaper', 'mais barato') : t('more expensive', 'mais caro')
  return change < 0 ? t('less to read', 'menos para ler') : t('more to read', 'mais para ler')
}

/** How many came out right, and how long a person waited for it. */
export function factsOf(
  language: LanguageId,
  { right, wait }: { right?: { passed: number; total: number }; wait?: number },
  { whole, waits }: { whole: boolean; waits?: boolean },
): string[] {
  const t = sayIn(language)
  const count = right && [int(language, right.passed), int(language, right.total)]
  return [
    ...(count
      ? [
          whole
            ? t(`${count[0]} of ${count[1]} right`, `${count[0]} de ${count[1]} certas`)
            : t(`${count[0]} of ${count[1]} facts kept`, `${count[0]} de ${count[1]} fatos mantidos`),
        ]
      : []),
    ...(wait === undefined
      ? []
      : [
          waits
            ? t(`${duration(language, wait)} of waiting`, `${duration(language, wait)} de espera`)
            : duration(language, wait),
        ]),
  ]
}

/** How many fewer came out right than with nothing installed. */
export function fewerWords(language: LanguageId, fewer: number, whole: boolean): string {
  const t = sayIn(language)
  const count = int(language, fewer)
  if (!whole)
    return t(
      `${count} fewer ${fewer === 1 ? 'fact' : 'facts'}`,
      `${count} ${fewer === 1 ? 'fato' : 'fatos'} a menos`,
    )
  return t(`${count} fewer right`, `${count} ${fewer === 1 ? 'certa' : 'certas'} a menos`)
}

/** What one job cost, for the line that a pointer brings out. */
export const eachWords = (language: LanguageId, each: number): string =>
  sayIn(language)(
    `${valueOf(language, 'price', { value: each })} a job`,
    `${valueOf(language, 'price', { value: each })} por tarefa`,
  )

/** A part of a sentence: plain words, or something that a person types or does and that stands out. */
export type Part = { text: string; is?: 'typed' | 'done' | 'good' | 'bad' }

const MOST = 6

/** The jobs of a line, as commands where a person knows them by one, joined for the middle of a sentence. */
function listed(language: LanguageId, jobs: string[]): Part[] {
  const t = sayIn(language)
  const words = jobs.slice(0, MOST).map(jobWords)
  if (words.length === 0) return [{ text: t('everyday jobs', 'tarefas do dia a dia'), is: 'done' }]
  const typed = words.every((one) => one.typed)
  const last = ` ${t('and', 'e')} `
  return words.flatMap((one, index): Part[] => {
    const part: Part = typed
      ? { text: one.typed ?? '', is: 'typed' }
      : { text: small(one.name[language]), is: 'done' }
    return index === 0 ? [part] : [{ text: index === words.length - 1 ? last : ', ' }, part]
  })
}

const allTyped = (jobs: string[]): boolean => jobs.length > 0 && jobs.every((job) => jobWords(job).typed)

/** Whether the jobs of a line are said as something that a person does, not as a command or a kind of work. */
const toDo = (jobs: string[]): boolean => jobs.length > 0 && !allTyped(jobs)

/** The Portuguese word before a command, or before a kind of work. */
const before = (jobs: string[]): string => (jobs.length > 0 ? 'com' : 'em')

export function payParts(language: LanguageId, { kind, jobs, change, missing, first, how }: Use): Part[] {
  const t = sayIn(language)
  const size: Part = { text: share(language, change), is: first ? 'done' : 'good' }
  const start = first
    ? toDo(jobs)
      ? t('So far it pays off to ', 'Até agora compensa para ')
      : t('So far it pays off for ', `Até agora compensa ${before(jobs)} `)
    : toDo(jobs)
      ? t('Use it to ', 'Use para ')
      : t('Use it for ', `Use ${before(jobs)} `)
  const why: Part[] =
    kind === 'whole'
      ? [{ text: t(': each job is ', ': cada tarefa fica ') }, size, { text: t(' cheaper', ' mais barata') }]
      : [
          { text: ': ' },
          size,
          { text: t(' less to read, and nothing is lost', ' menos para ler, e nada se perde') },
        ]
  const loss: Part[] = missing
    ? [{ text: t(`. Missing: ${missing.en}`, `. Faltam: ${missing['pt-br']}`) }]
    : []
  const pairs: Part[] = first ? [{ text: `. ${capital(recordedWords(language, first))}` }] : []
  const way: Part[] = how ? [{ text: ` ${how[language]}` }] : []
  return [{ text: start }, ...listed(language, jobs), ...way, ...why, ...loss, ...pairs, { text: '.' }]
}

function because(language: LanguageId, leave: Exclude<Leave, { kind: 'simpler' | 'nothing' }>): Part[] {
  const t = sayIn(language)
  const size: Part = { text: share(language, leave.change), is: 'bad' }
  if (leave.kind === 'dearer')
    return [
      { text: t(': each job is ', ': cada tarefa fica ') },
      size,
      { text: t(' more expensive.', ' mais cara.') },
    ]
  if (leave.kind === 'longer') return [{ text: ': ' }, size, { text: t(' more to read.', ' mais para ler.') }]
  return [{ text: ': ' }, { text: t('facts get lost', 'fatos se perdem'), is: 'bad' }, { text: '.' }]
}

export function leaveParts(language: LanguageId, leave: Leave, name: string): Part[] {
  const t = sayIn(language)
  if (leave.kind === 'nothing')
    return [
      ...(leave.when
        ? [
            { text: t('Leave it when ', 'Não use quando ') },
            { text: leave.when[language], is: 'done' as const },
          ]
        : [
            { text: t('Leave it when you want to ', 'Não use se você quer ') },
            { text: t('save money', 'gastar menos'), is: 'done' as const },
          ]),
      {
        text: t(
          `: ${int(language, leave.pairs)} pairs of jobs show no clear saving.`,
          `: ${int(language, leave.pairs)} pares de tarefas não mostram economia clara.`,
        ),
      },
    ]
  if (leave.kind === 'simpler') {
    const way: Part = { text: small(leave.name[language]), is: 'done' }
    const why = leave.better
      ? t(': that is cheaper still.', ': fica ainda mais barato.')
      : t(`: ${name} is not proven to be better.`, `: não está provado que ${name} ganha.`)
    return [
      { text: t('Leave it when ', 'Não use se ') },
      way,
      { text: t(' is enough', ' já basta') },
      { text: why },
    ]
  }
  const start = toDo(leave.jobs)
    ? t('Leave it when you ', 'Não use para ')
    : t('Leave it for ', `Não use ${before(leave.jobs)} `)
  return [{ text: start }, ...listed(language, leave.jobs), ...because(language, leave)]
}

/** A saving that is no advice yet, in the words of the verdict above it. */
export function openParts(language: LanguageId, { jobs, change }: Open): Part[] {
  const t = sayIn(language)
  const start = toDo(jobs)
    ? t('Still open when you ', 'Ainda em aberto para ')
    : t('Still open for ', `Ainda em aberto ${before(jobs)} `)
  return [
    { text: start },
    ...listed(language, jobs),
    { text: t(': each job is ', ': cada tarefa fica ') },
    { text: share(language, change), is: 'done' },
    { text: t(' cheaper, but more may fail.', ' mais barata, mas pode haver mais falhas.') },
  ]
}

export const earlyWords = (language: LanguageId, early: NonNullable<Advice['early']>): string =>
  sayIn(language)(
    `Too early to say: ${recordedWords(language, early)}.`,
    `Cedo para dizer: ${recordedWords(language, early)}.`,
  )
