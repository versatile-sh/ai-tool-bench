import { int } from '../format.ts'
import type { LanguageId } from '../languages.ts'

type Said = (count: string) => [en: string, pt: string]

/** A sentence about a count, with one wording for exactly one and another for any other number. */
const counted =
  (one: Said, many: Said) =>
  (language: LanguageId, count: number): string =>
    (count === 1 ? one : many)(int(language, count))[language === 'en' ? 0 : 1]

export const unchangedWords = counted(
  (n) => [`${n} did not change`, `${n} não mudou`],
  (n) => [`${n} did not change`, `${n} não mudaram`],
)

export const unnumberedWords = counted(
  (n) => [`${n} has no published numbers.`, `${n} não tem números publicados.`],
  (n) => [`${n} have no published numbers.`, `${n} não têm números publicados.`],
)

type Rounds = { lost: number; of: number }

/** Why a job has no time, or a time from only some of its runs. */
export function untimedWords(language: LanguageId, { lost, of }: Rounds): string {
  const [all, kept] = [int(language, of), int(language, of - lost)]
  if (lost < of)
    return language === 'en'
      ? `Time from ${kept} of ${all} runs: the computer was busy in the others.`
      : `Tempo de ${kept} das ${all} vezes: nas outras o computador estava ocupado.`
  if (of === 1)
    return language === 'en'
      ? 'Time not measured: the computer was busy.'
      : 'Tempo não medido: o computador estava ocupado.'
  return language === 'en'
    ? `Time not measured: the computer was busy in all ${all} runs.`
    : `Tempo não medido: o computador estava ocupado nas ${all} vezes.`
}

/** The parts of the time that come from fewer rounds than the rest of the score. */
export function besideWorkWords(language: LanguageId, { lost, of }: Rounds): string {
  const [all, kept] = [int(language, of), int(language, of - lost)]
  return language === 'en'
    ? `Tools and the rest come from ${kept} of ${all} rounds: the others ran beside other work.`
    : `Ferramentas e o resto vêm de ${kept} das ${all} rodadas: as outras rodaram ao lado de outro trabalho.`
}

export const droppedWords = counted(
  (n) => [`${n} job without these numbers is left out.`, `${n} tarefa sem esses números ficou de fora.`],
  (n) => [`${n} jobs without these numbers are left out.`, `${n} tarefas sem esses números ficaram de fora.`],
)
