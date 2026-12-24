import type { ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router'
import { rises, sortWord, type Column, type Sort } from '../../../src/data/proofs.ts'
import { useHydrated } from '../use-hydrated.ts'
import { useLanguage } from '../use-language.ts'

/** The address of this page with one word of the query changed, and without scripts at the table itself. */
export function useAsked(table: string) {
  const [params] = useSearchParams()
  const hydrated = useHydrated()
  return (param: string, value: string | undefined) => {
    const next = new URLSearchParams(params)
    if (value === undefined) next.delete(param)
    else next.set(param, value)
    return { search: next.size > 0 ? `?${next}` : '', ...(!hydrated && { hash: `#${table}` }) }
  }
}

/** Which head a table is sorted by, and where a click on each head leads. */
export type Sorting = {
  heads: Column[]
  sort: Sort
  first: Sort
  label: (head: Column) => string
  /** The word of the address that holds the order of this list. */
  key: string
  table: string
}

const directionOf = (sort: Sort): 'ascending' | 'descending' => (rises(sort) ? 'ascending' : 'descending')

function Arrow({ of }: { of?: Sort }) {
  return (
    <svg className="s-arrow" viewBox="0 0 8 8" aria-hidden="true" data-direction={of && directionOf(of)}>
      <path d="M4 1.5 7.25 6.5H.75Z" />
    </svg>
  )
}

/** A click sorts by the head with its best on top, and the same head once more turns the list round. */
function SortLink({
  head,
  sorting,
  after,
  onClick,
}: {
  head: Column
  sorting: Sorting
  /** The arrow stands behind the words, where they are the ones that line up with the column. */
  after?: boolean
  onClick?: (link: HTMLElement) => void
}) {
  const { sort, first, label, key, table } = sorting
  const asked = useAsked(table)
  const on = sort.by === head
  const next = { by: head, back: on && !sort.back }
  const word = next.by === first.by && next.back === first.back ? undefined : sortWord(next)
  return (
    <Link
      to={asked(key, word)}
      aria-current={on ? 'true' : undefined}
      preventScrollReset
      replace
      onClick={onClick && ((event) => onClick(event.currentTarget))}
    >
      {!after && <Arrow of={on ? sort : undefined} />}
      {label(head)}
      {after && <Arrow of={on ? sort : undefined} />}
    </Link>
  )
}

/** One head of the table as a screen reader knows it, with the link that sorts by it. */
export function ColumnHead({
  head,
  sorting,
  after,
  children,
}: {
  head: Column
  sorting: Sorting
  after?: boolean
  children?: ReactNode
}) {
  const on = sorting.sort.by === head
  return (
    <span role="columnheader" data-cell={head} aria-sort={on ? directionOf(sorting.sort) : undefined}>
      <SortLink head={head} sorting={sorting} after={after} />
      {children}
    </span>
  )
}

const shut = (link: HTMLElement): void => link.closest<HTMLElement>('[popover]')?.hidePopover()

/** The one choice of the order where the heads do not fit; it opens and closes without scripts. */
export function SortChoice({ sorting }: { sorting: Sorting }) {
  const { t } = useLanguage()
  const { heads, sort, label, key, table } = sorting
  const menu = `${table}-${key}`
  return (
    <div className="s-sortby" data-unwritten>
      <button type="button" popoverTarget={menu}>
        <span>{t('Sort by', 'Ordenar por')}</span>
        <b>{label(sort.by)}</b>
        <Arrow of={sort} />
      </button>
      <ul id={menu} popover="auto" aria-label={t('Sort by', 'Ordenar por')}>
        {heads.map((head) => (
          <li key={head}>
            <SortLink head={head} sorting={sorting} after onClick={shut} />
          </li>
        ))}
      </ul>
    </div>
  )
}
