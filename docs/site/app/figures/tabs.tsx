import type { ReactNode } from 'react'
import { createPath, useMatch, type To } from 'react-router'
import { RouteLink } from '../kit/router/route-link.tsx'
import './tabs.css'

export type Tab = { to: To; label: ReactNode; count?: number | string; end?: boolean; current?: boolean }

const addressOf = (to: To): string => (typeof to === 'string' ? to : createPath(to))

/** One tab. Without `current` it is the chosen one while its address is, or starts, the address of the page. */
function TabLink({
  to,
  end = false,
  current,
  children,
}: Omit<Tab, 'label' | 'count'> & { children: ReactNode }) {
  const address = addressOf(to)
  const matched = useMatch({ path: address.split(/[?#]/)[0] || '.', end }) !== null
  return (
    <RouteLink
      to={address}
      aria-current={(current ?? matched) ? 'page' : undefined}
      className="k-segment"
      preventScrollReset
      viewTransition
    >
      {children}
    </RouteLink>
  )
}

/** The tabs of a page in the segmented control of the family. Each one is a link with its own address, chosen by it or by `current`; the actions of the page stand at the end of the row. */
export function Tabs({ items, label, actions }: { items: Tab[]; label: string; actions?: ReactNode }) {
  return (
    <div className="f-tabs">
      <nav aria-label={label} className="k-segmented">
        {items.map(({ label: name, count, ...tab }) => (
          <TabLink key={addressOf(tab.to)} {...tab}>
            {name}
            {count !== undefined && <small>{count}</small>}
          </TabLink>
        ))}
      </nav>
      {actions && <div className="f-actions">{actions}</div>}
    </div>
  )
}
