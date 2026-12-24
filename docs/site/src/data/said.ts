import { MEASURES } from './measures.ts'
import type { Words } from './status.ts'

const NOUNS: Record<string, string> = {
  output: 'saída',
  reply: 'resposta',
  diff: 'mudança mostrada',
  page: 'página',
  text: 'texto',
}

const FIXED: Record<string, string> = {
  'cheaper job': 'tarefa mais barata',
  'more expensive job': 'tarefa mais cara',
  cheaper: 'mais barato',
  'more expensive': 'mais caro',
  faster: 'mais rápido',
  slower: 'mais lento',
  'less memory': 'menos memória',
  'more memory': 'mais memória',
  'smaller code': 'código menor',
  'larger code': 'código maior',
  'fewer tokens in total': 'menos tokens no total',
  'more tokens in total': 'mais tokens no total',
  'fewer turns': 'menos idas ao modelo',
  'more turns': 'mais idas ao modelo',
  'fewer lines': 'menos linhas',
  'more lines': 'mais linhas',
  'fewer code lines': 'menos linhas de código',
  'more code lines': 'mais linhas de código',
  'fewer output tokens': 'menos tokens escritos',
  'more output tokens': 'mais tokens escritos',
  'fewer input tokens': 'menos tokens de entrada',
  'more input tokens': 'mais tokens de entrada',
  'fewer new input tokens': 'menos entrada nova',
  'more new input tokens': 'mais entrada nova',
  'fewer tokens read from the cache': 'menos leitura do cache',
  'more tokens read from the cache': 'mais leitura do cache',
  'fewer tokens stored in the cache': 'menos gravação no cache',
  'more tokens stored in the cache': 'mais gravação no cache',
  'fewer tokens given to the model': 'menos texto entregue ao modelo',
  'more tokens given to the model': 'mais texto entregue ao modelo',
  'fewer points lost': 'menos pontos perdidos',
  'more points lost': 'mais pontos perdidos',
}

const sized = (said: string): string | undefined => {
  const found = /^(shorter|longer) (\w+)( after the cut of the host)?$/.exec(said)
  const noun = NOUNS[found?.[2] ?? '']
  if (!found || !noun) return undefined
  const size = found[1] === 'shorter' ? 'menor' : 'maior'
  const after = found[3] ? ' depois do corte do programa do agente' : ''
  return `${noun} ${size}${after}`
}

const counted = (said: string): string | undefined => {
  const found = /^(fewer|more) (.+)$/.exec(said)
  const name = MEASURES[found?.[2] ?? '']?.name['pt-br']
  return found && name ? `${found[1] === 'fewer' ? 'menos' : 'mais'} ${name.toLowerCase()}` : undefined
}

/** The Portuguese of the plain words that a result gives to a proven verdict; none when they are unknown. */
export const portugueseOfSaid = (said: string): string | undefined =>
  FIXED[said] ?? sized(said) ?? counted(said)

export const saidOf = (said: string | undefined): Words | undefined =>
  said ? { en: said, 'pt-br': portugueseOfSaid(said) ?? said } : undefined
