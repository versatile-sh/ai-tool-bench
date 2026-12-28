import type { Words } from '../../../src/data/status.ts'
import type { Tone } from '../../../src/data/tone.ts'

export const TONES: Tone[] = ['good', 'even', 'bad', 'none']

export const TONE_NAMES: Record<Tone, Words> = {
  good: { en: 'worth it', 'pt-br': 'valem a pena' },
  bad: { en: 'not worth it', 'pt-br': 'não compensam' },
  even: { en: 'no clear difference', 'pt-br': 'sem diferença clara' },
  none: { en: 'not tested yet', 'pt-br': 'ainda sem teste' },
}
