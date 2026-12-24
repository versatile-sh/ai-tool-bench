import { int } from '../format.ts'
import type { Verdict } from './model.ts'
import type { Words } from './status.ts'

/**
 * What to write beside a result that is not proven: the size a change needs for a test like this one to
 * prove it. The sign of `visible` is the direction of the better values.
 */
export function seenOf(found: { visible?: number; verdict?: Verdict } | undefined): Words | undefined {
  const visible = found?.visible
  if (found?.verdict !== 'not proven' || visible === undefined) return undefined
  const size = Math.round(Math.abs(visible))
  if (size === 0) return undefined
  const [en, pt] = visible < 0 ? ['saving', 'uma economia'] : ['gain', 'um ganho']
  const smaller = visible < 0 ? 'Uma menor' : 'Um menor'
  const seen = visible < 0 ? 'vista' : 'visto'
  return {
    en: `A test of this size would prove a ${en} of ${int('en', size)}% or more in about 8 of 10 repeats. A smaller one is easy to miss.`,
    'pt-br': `Um teste deste tamanho comprovaria ${pt} de ${int('pt-br', size)}% ou mais em cerca de 8 de cada 10 repetições. ${smaller} passa fácil sem ser ${seen}.`,
  }
}
