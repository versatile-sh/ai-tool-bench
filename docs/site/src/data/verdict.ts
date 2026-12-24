import type { Copy } from '../i18n/en.ts'
import type { Facts, Paired, State } from './model.ts'

/** How a verdict reads: confirmed, confirmed but hiding information, not settled, or worse. */
export type Tone = 'good' | 'hides' | 'open' | 'bad'

export const TONES: Tone[] = ['good', 'hides', 'open', 'bad']

export type MetricKind = 'tokens' | 'lines' | 'cost' | 'latency' | 'other'

export function kindOf(metric: string): MetricKind {
  if (/token|bytes/i.test(metric)) return 'tokens'
  if (/lines/i.test(metric)) return 'lines'
  if (/cost/i.test(metric)) return 'cost'
  if (/latency|duration/i.test(metric)) return 'latency'
  return 'other'
}

export const hides = (facts: Facts | undefined): boolean => facts !== undefined && facts.kept < facts.wanted

/** Green is only for a saving that is proven and kept its quality: shorter is not better by itself. */
export function toneOf(paired: Paired, facts?: Facts, state?: State): Tone {
  if (paired.verdict === 'worsens' || state === 'costs-more') return 'bad'
  if (state === 'saves-quality-held') return 'good'
  if (state === 'saves-quality-lost') return 'hides'
  if (!state && paired.verdict === 'improves' && hides(facts)) return 'hides'
  return 'open'
}

export function verdictLabel(
  copy: Copy,
  paired: Paired,
  kind: MetricKind,
  facts?: Facts,
  state?: State,
): string {
  if (state) return state === 'saves-quality-lost' && facts ? copy.states.hides : copy.states[state]
  if (paired.verdict === 'worsens') return copy.verdict.worsens[kind]
  if (paired.verdict !== 'improves') return copy.verdict[paired.verdict]
  return hides(facts)
    ? copy.verdict.hides[kind === 'tokens' ? 'tokens' : 'other']
    : copy.verdict.improves[kind]
}
