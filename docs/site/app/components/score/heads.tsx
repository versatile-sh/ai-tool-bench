import { Link, useSearchParams } from 'react-router'
import { rises, sortWord, type Column, type Sort } from '../../../src/data/proofs.ts'
import { RoundButton } from '../../kit/button.tsx'
import { Icon } from '../../kit/icon.tsx'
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
      className="k-popup-item"
      to={asked(key, word)}
      aria-current={on ? 'true' : undefined}
      data-selected={on || undefined}
      data-rises={(on && rises(sort)) || undefined}
      preventScrollReset
      replace
      onClick={onClick && ((event) => onClick(event.currentTarget))}
    >
      {label(head)}
      {on && <Icon name="caret-down" />}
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
      <RoundButton icon="swap" label={said} size="small" popoverTarget={menu} />
      <ul className="k-popup" id={menu} popover="auto" aria-label={t('Sort by', 'Ordenar por')}>
        {heads.map((head) => (
          <li key={head}>
            <SortLink head={head} sorting={sorting} onClick={shut} />
          </li>
        ))}
      </ul>
    </div>
  )
}
