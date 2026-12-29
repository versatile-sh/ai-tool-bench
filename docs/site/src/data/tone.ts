import { isSlight } from './duel.ts'
import { lostIn, type Proof } from './proofs.ts'
import type { Answer, Filled } from './scorecard.ts'
import type { Words } from './status.ts'

/** Green, yellow and red for a result, and grey for a tool without any: the only colours of a result on this site. */
export const TONES = ['good', 'even', 'bad', 'none'] as const

export type Tone = (typeof TONES)[number]

/** `catch` stands only beside `good`: a simpler way does as well, or the work is not proven yet. `lossy` marks a yellow saving that loses something. */
export type Toned = { tone: Tone; catch: boolean; lossy?: boolean }

/**
 * The one rule for the colour of a result. A change under one per cent is no difference, and a saving is green only
 * while the work stays as good and nothing is lost. A way of our own needs at least as many right jobs as no tool.
 */
export function toneOf(answer: Answer | undefined): Toned {
  if (!answer) return { tone: 'none', catch: false }
  const { change, proven, spoiled, fewer, lost, doubt, simpler, luck, strict } = answer
  const moved = proven && !isSlight(change)
  if (spoiled || (moved && (change > 0 || fewer))) return { tone: 'bad', catch: false }
  if (!moved) return { tone: 'even', catch: false }
  if (lost) return { tone: 'even', catch: false, lossy: true }
  if (strict) return { tone: 'even', catch: false }
  return { tone: 'good', catch: doubt === true || simpler !== undefined || luck !== undefined }
}

/** Whether a cheaper result is yellow only by the stricter rule for our own ways. */
export const isStrict = (answer: Answer | undefined): boolean =>
  answer?.strict === true && answer.proven && !answer.lost && answer.change < 0 && !isSlight(answer.change)

/** The colour of one measure: a proven gain or loss that is no trifle. A gain has none where the work got worse. */
export function toneOfRow({
  proven,
  mark,
  doubt,
  sides: [without, own],
}: Filled): 'good' | 'bad' | undefined {
  if (!proven || mark === 'same') return undefined
  if (without.value && isSlight(100 * (own.value / without.value - 1))) return undefined
  if (mark === 'worse') return 'bad'
  return doubt ? undefined : 'good'
}

/** The colour of one example: green only when it got smaller with nothing lost, red when it got bigger. */
export function toneOfChange(change: number, lost: boolean): 'good' | 'even' | 'bad' {
  if (isSlight(change)) return 'even'
  if (change > 0) return 'bad'
  return lost ? 'even' : 'good'
}

/** The colour of one recorded text, by how its length went and what of it is gone. */
export const toneOfProof = (proof: Proof): 'good' | 'even' | 'bad' =>
  toneOfChange(proof.change, lostIn(proof) > 0)

/** Beside a green result, on a yellow badge. */
export const WITH_CATCH: Words = { en: 'with a catch', 'pt-br': 'com ressalva' }

/** What each colour says, for the pages and for programs, which see no colour. */
export const TONE_MEANINGS: Record<Tone | 'catch' | 'job', Words> = {
  good: {
    en: 'Green: proven cheaper, or shorter to read, and the work stays as good.',
    'pt-br': 'Verde: mais barato, ou mais curto de ler, com prova, e o trabalho continua tão bom.',
  },
  even: {
    en: 'Yellow: no clear difference, or cheaper while the text loses something, or a program of ours that is cheaper with fewer right jobs.',
    'pt-br':
      'Amarelo: sem diferença clara, ou mais barato com um texto que perde algo, ou um programa nosso que sai mais barato com menos tarefas certas.',
  },
  bad: {
    en: 'Red: proven more expensive, or longer to read, or fewer right answers.',
    'pt-br': 'Vermelho: mais caro, ou mais longo de ler, com prova, ou menos respostas certas.',
  },
  none: { en: 'Grey: not tested yet.', 'pt-br': 'Cinza: ainda sem teste.' },
  catch: {
    en: 'With a catch: it is green, but a simpler way does as well, or the test cannot show yet that the work stays as good, or with all questions counted together the saving could be luck.',
    'pt-br':
      'Com ressalva: é verde, mas um jeito mais simples faz igual, ou o teste ainda não mostra que o trabalho continua tão bom, ou, contando todas as perguntas juntas, a economia pode ser sorte.',
  },
  job: {
    en: 'In a list of jobs or examples a colour is about that one: green when it got better and nothing was lost, yellow when it changed by under one per cent or something was lost, red when it got worse.',
    'pt-br':
      'Numa lista de tarefas ou exemplos, a cor fala só daquele caso: verde quando melhorou sem perder nada, amarelo quando mudou menos de um por cento ou algo se perdeu, vermelho quando piorou.',
  },
}
