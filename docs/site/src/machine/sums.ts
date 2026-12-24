import type { Facts, Item } from '../data/model.ts'
import type { Words } from '../data/status.ts'
import { KINDS } from '../i18n/asked.ts'
import { absent, both } from './say.ts'

export const tenth = (value: number): number => Math.round(value * 10) / 10

export const NO_TYPICAL = absent(
  'No example has a value above zero on both sides, so there is no typical change.',
  'Nenhum exemplo tem valor acima de zero nos dois lados, então não há mudança típica.',
)

export const NOTHING = absent(
  'No example has this number on both sides.',
  'Nenhum exemplo tem este número nos dois lados.',
)

const FROM_NOTHING = absent(
  'The example in the middle has nothing without the tool, so its change has no percentage.',
  'O exemplo do meio não tem nada sem a ferramenta, então a mudança não tem porcentagem.',
)

export const NO_FACTS = absent(
  'This test counts no facts in a text. The checks say what it compares.',
  'Este teste não conta fatos num texto. As conferências dizem o que ele compara.',
)

export type Kept = { kind: string; name: Words; kept: number; of: number }

/** What a side still shows of each kind of fact, over some examples; nothing when the case tells no kinds apart. */
export function keptByKind(items: Item[], arm: string): Kept[] {
  const sums = new Map<string, { kept: number; of: number }>()
  for (const { facts } of items)
    for (const [kind, { wanted, arms }] of Object.entries(facts?.kinds ?? {})) {
      const { kept, of } = sums.get(kind) ?? { kept: 0, of: 0 }
      sums.set(kind, { kept: kept + (arms[arm] ?? wanted), of: of + wanted })
    }
  return [...sums].map(([kind, { kept, of }]) => {
    const name = KINDS[kind]
    return { kind, name: both((language) => name?.[language][1] ?? kind), kept, of }
  })
}

export const factsOf = ({ kept, wanted }: Facts, kinds: Kept[] = []) =>
  Object.assign(
    { kept, of: wanted, lost_pct: wanted > 0 ? tenth((100 * (wanted - kept)) / wanted) : 0 },
    kinds.length > 0 && { by_kind: kinds },
  )

export type Values = [without: number, own: number][]

export const valuesOf = (items: Item[], measure: string, arm: string, against: string): Values =>
  items.flatMap(({ metrics }) => {
    const [without, own] = [metrics[measure]?.[against], metrics[measure]?.[arm]]
    return without === undefined || own === undefined ? [] : [[without, own]]
  })

const middleOf = (values: number[]): number | undefined => {
  const sorted = values.toSorted((a, b) => a - b)
  const half = sorted.length >> 1
  const [low, high] = [sorted[half - 1], sorted[half]]
  return high === undefined || sorted.length % 2 || low === undefined ? high : (low + high) / 2
}

/** The change in per cent; from nothing to nothing it is none, and from nothing to something it has no end. */
const changeOf = (without: number, own: number): number =>
  own === without ? 0 : without > 0 ? 100 * (own / without - 1) : Infinity

/** What the examples say one by one: how many became smaller, larger or stayed, and the one in the middle. */
export function oneByOne(values: Values) {
  const count = (is: (without: number, own: number) => boolean): number =>
    values.filter(([without, own]) => is(without, own)).length
  const middle = middleOf(values.map(([without, own]) => changeOf(without, own)))
  return {
    middle_change_pct:
      middle === undefined ? NOTHING : Number.isFinite(middle) ? tenth(middle) : FROM_NOTHING,
    examples_less: count((without, own) => own < without),
    examples_same: count((without, own) => own === without),
    examples_more: count((without, own) => own > without),
  }
}
