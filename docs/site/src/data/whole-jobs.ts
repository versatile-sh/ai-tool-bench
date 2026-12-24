import type { Case } from './model.ts'

/** Whether an AI did the jobs of a test. Every other test compares texts or programs. */
export const didByModel = (entry: Case): boolean => (entry.harness.model ?? 'none') !== 'none'
