import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import type { Weighted } from './model.ts'
import type { Words } from './status.ts'

const PARTS = [
  { key: 'attempts', constant: 'quality', name: { en: 'quality', 'pt-br': 'qualidade' } },
  { key: 'price', constant: 'price', name: { en: 'price', 'pt-br': 'preço' } },
  { key: 'time', constant: 'time', name: { en: 'time', 'pt-br': 'tempo' } },
] as const

export type Joined = {
  change?: number | undefined
  interval?: [number, number] | undefined
  /** Why there is no joined number. */
  withheld?: Words | undefined
  parts: { name: Words; weight: number; change?: number | undefined }[]
}

const LOSES: Words = {
  en: 'No joined number, because the work gets worse.',
  'pt-br': 'Sem número juntado, porque o trabalho piora.',
}
const MISSING: Words = {
  en: 'No joined number, because one of its parts was not measured.',
  'pt-br': 'Sem número juntado, porque uma das partes não foi medida.',
}

const weightsFile = (): string => {
  const file = join(dataRoot(), 'internal/weigh/weigh.go')
  return existsSync(file) ? readFileSync(file, 'utf8') : ''
}

/** The joined number with the weights that the engine fixed in its source; nothing while they cannot be read. */
export function joinedOf(weighted: Weighted | undefined, source = weightsFile()): Joined | undefined {
  if (!weighted) return undefined
  const parts = PARTS.flatMap(({ key, constant, name }) => {
    const weight = Number(source.match(new RegExp(`\\b${constant}\\s*=\\s*([\\d.]+)`))?.[1])
    return weight > 0 ? [{ name, weight: weight * 100, change: weighted[key] }] : []
  })
  if (parts.length !== PARTS.length) return undefined
  const withheld = weighted.withheld && (weighted.withheld === 'loses quality' ? LOSES : MISSING)
  return { change: weighted.change, interval: weighted.interval, withheld: withheld || undefined, parts }
}
