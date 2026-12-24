import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../kit/state.tsx'

export const TONES: Tone[] = ['mid', 'unknown', 'bad', 'good', 'same', 'none']

export const TONE_NAMES: Record<Tone, Words> = {
  good: { en: 'worth it', 'pt-br': 'valem a pena' },
  mid: { en: 'with a catch', 'pt-br': 'com ressalva' },
  bad: { en: 'not worth it', 'pt-br': 'não compensam' },
  even: { en: 'no clear difference', 'pt-br': 'sem diferença clara' },
  unknown: { en: 'no clear saving so far', 'pt-br': 'sem economia clara até agora' },
  same: { en: 'no difference', 'pt-br': 'sem diferença' },
  none: { en: 'no result yet', 'pt-br': 'sem resultado' },
}
