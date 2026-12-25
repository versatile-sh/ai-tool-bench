import { Link, useSearchParams } from 'react-router'
import { rises, sortWord, type Column, type Sort } from '../../../src/data/proofs.ts'
import { Phosphor } from '../../kit/phosphor.tsx'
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
  onClick,
}: {
  head: Column
  sorting: Sorting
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
      {label(head)}
      <Arrow of={on ? sort : undefined} />
    </Link>
  )
}

const shut = (link: HTMLElement): void => link.closest<HTMLElement>('[popover]')?.hidePopover()

/** The one choice of the order, behind a small button; it opens and closes without scripts. */
export function SortChoice({ sorting }: { sorting: Sorting }) {
  const { t } = useLanguage()
  const { heads, sort, label, key, table } = sorting
  const menu = `${table}-${key}`
  const said = `${t('Sort by', 'Ordenar por')}: ${label(sort.by)}`
  return (
    <div className="s-sortby" data-unwritten>
      <button type="button" className="k-button" popoverTarget={menu} title={said} aria-label={said}>
        <Phosphor name="swap" />
      </button>
      <ul id={menu} popover="auto" aria-label={t('Sort by', 'Ordenar por')}>
        {heads.map((head) => (
          <li key={head}>
            <SortLink head={head} sorting={sorting} onClick={shut} />
          </li>
        ))}
      </ul>
    </div>
  )
}
