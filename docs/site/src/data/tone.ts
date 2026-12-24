import { isSlight } from './duel.ts'
import { isSmallLoss } from './loss.ts'
import { lostIn, type Proof } from './proofs.ts'
import type { Answer, Filled } from './scorecard.ts'
import type { Words } from './status.ts'

/** Green, yellow and red for a result, and grey for a tool without any: the only colours of a result on this site. */
export const TONES = ['good', 'even', 'bad', 'none'] as const

export type Tone = (typeof TONES)[number]

/** `catch` stands only beside `good`: something small is lost, a simpler way does as well, or the work is not proven yet. */
export type Toned = { tone: Tone; catch: boolean }

/**
 * The one rule for the colour of a result. A change under one per cent is no difference, and a saving counts only
 * while the work stays as good.
 */
export function toneOf(answer: Answer | undefined): Toned {
  if (!answer) return { tone: 'none', catch: false }
  const { change, proven, spoiled, fewer, doubt, simpler } = answer
  const moved = proven && !isSlight(change)
  if (spoiled || (moved && (change > 0 || fewer))) return { tone: 'bad', catch: false }
  if (!moved) return { tone: 'even', catch: false }
  return { tone: 'good', catch: doubt === true || simpler !== undefined }
}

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

/** The colour of one example: less is green while no more than a small part of it is lost, and more is red. */
export function toneOfProof(proof: Proof): 'good' | 'bad' | undefined {
  if (isSlight(proof.change)) return undefined
  if (proof.change > 0) return 'bad'
  return isSmallLoss(lostIn(proof)) ? 'good' : undefined
}

/** Beside a green result, on a yellow badge. */
export const WITH_CATCH: Words = { en: 'with a catch', 'pt-br': 'com ressalva' }

/** What each colour says, for the pages and for programs, which see no colour. */
export const TONE_MEANINGS: Record<Tone | 'catch' | 'job', Words> = {
  good: {
    en: 'Green: proven cheaper, or shorter to read, and the work stays as good.',
    'pt-br': 'Verde: mais barato, ou mais curto de ler, com prova, e o trabalho continua tão bom.',
  },
  even: { en: 'Yellow: no clear difference.', 'pt-br': 'Amarelo: sem diferença clara.' },
  bad: {
    en: 'Red: proven more expensive, or longer to read, or fewer right answers.',
    'pt-br': 'Vermelho: mais caro, ou mais longo de ler, com prova, ou menos respostas certas.',
  },
  none: { en: 'Grey: no result yet.', 'pt-br': 'Cinza: ainda sem resultado.' },
  catch: {
    en: 'With a catch: it is green, but something small is lost, a simpler way does as well, or it is not proven yet that the work stays as good.',
    'pt-br':
      'Com ressalva: é verde, mas algo pequeno se perde, um jeito mais simples faz igual, ou ainda não está provado que o trabalho continua tão bom.',
  },
  job: {
    en: 'In the list of jobs a colour is about that one job: green when it got better and kept its right answers, yellow when it changed by under one per cent or lost a right answer, red when it got worse.',
    'pt-br':
      'Na lista de tarefas, a cor fala só daquela tarefa: verde quando melhorou e manteve as respostas certas, amarelo quando mudou menos de um por cento ou perdeu uma resposta certa, vermelho quando piorou.',
  },
}
