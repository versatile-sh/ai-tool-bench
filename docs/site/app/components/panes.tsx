import type { ReactNode } from 'react'
import type { To } from 'react-router'
import { easeHeight } from '../figures/motion.tsx'
import { Tabs } from '../figures/tabs.tsx'
import { Phosphor, type Drawing } from '../figures/drawing.tsx'
import './panes.css'

export type Pane = {
  id: string
  /** The address that opens it. */
  to: To
  drawing?: Drawing
  name: string
  /** Its name on a phone, where the full one has no room. */
  short?: string
  /** A small number after the name. */
  count?: number | string
  shows: ReactNode
}

/**
 * One card whose content changes with the address. Every pane stays in the page, so programs read all of it; the
 * links work without a script, and the height eases to the new content. `as` is the level of their hidden titles.
 */
export function Panes({
  id,
  label,
  open,
  as: Title = 'h2',
  panes,
  children,
}: {
  id: string
  label: string
  open: string
  as?: 'h2' | 'h3'
  panes: Pane[]
  /** What stands under the open pane and is the same for all. */
  children?: ReactNode
}) {
  return (
    <div className="panes k-card" id={id}>
      <Tabs
        label={label}
        items={panes.map(({ id: pane, to, drawing, name, short, count }) => ({
          to,
          count,
          current: pane === open,
          label: (
            <>
              {drawing && <Phosphor name={drawing} />}
              {short ? (
                <>
                  <span data-only="wide">{name}</span>
                  <span data-only="narrow">{short}</span>
                </>
              ) : (
                <span>{name}</span>
              )}
            </>
          ),
        }))}
      />
      <div className="panes-shown" ref={easeHeight}>
        {panes.map(({ id: pane, name, shows }) => (
          <section
            key={pane}
            className="pane"
            data-open={pane === open || undefined}
            aria-labelledby={`${id}-${pane}`}
          >
            <div>
              <Title className="p-hidden" id={`${id}-${pane}`}>
                {name}
              </Title>
              {shows}
            </div>
          </section>
        ))}
      </div>
      {children}
    </div>
  )
}
