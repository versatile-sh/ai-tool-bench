import type { ReactNode } from 'react'
import './panel.css'

type Heading = 'h2' | 'h3'

/** One part of a page without a frame: a thin title in the middle with its actions, a body and a foot. */
export function Panel({
  id,
  title,
  as: Title = 'h3',
  note,
  actions,
  foot,
  tool,
  children,
}: {
  id?: string
  title?: ReactNode
  as?: Heading
  note?: ReactNode
  actions?: ReactNode
  foot?: ReactNode
  tool?: string
  children: ReactNode
}) {
  return (
    <section className="f-panel k-card" id={id} data-tool={tool}>
      {(title || actions) && (
        <header className="f-panel-head">
          <div className="f-panel-title">
            {title && <Title>{title}</Title>}
            {note && <p>{note}</p>}
          </div>
          {actions && <div className="f-actions">{actions}</div>}
        </header>
      )}
      <div className="f-panel-body">{children}</div>
      {foot && <footer className="f-panel-foot">{foot}</footer>}
    </section>
  )
}

/** Cells of equal width in one row, divided by space. They fold on small screens. */
export function Cells({ columns, children }: { columns: 2 | 3 | 4; children: ReactNode }) {
  return (
    <div className="f-cells" data-columns={columns}>
      {children}
    </div>
  )
}

/** One cell: a small label above, a note under it. */
export function Cell({
  label,
  note,
  children,
}: {
  label?: ReactNode
  note?: ReactNode
  children: ReactNode
}) {
  return (
    <div className="f-cell">
      {label && <p className="f-label">{label}</p>}
      {children}
      {note && <p className="f-note">{note}</p>}
    </div>
  )
}
