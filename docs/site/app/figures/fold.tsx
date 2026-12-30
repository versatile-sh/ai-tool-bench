import type { ReactNode } from 'react'
import { Fold as KitFold } from '../kit/page.tsx'
import './fold.css'

/** The fold of the kit, with a quiet note after its title and a state or a number at the end of its row. */
export function Fold({
  title,
  note,
  side,
  children,
  ...rest
}: {
  title: ReactNode
  note?: ReactNode
  side?: ReactNode
  open?: boolean
  id?: string
  name?: string
  children: ReactNode
}) {
  return (
    <KitFold
      {...rest}
      title={
        <>
          <span className="f-fold-title">{title}</span>
          {note && <span className="f-fold-note">{note}</span>}
          {side && <span className="f-fold-side">{side}</span>}
        </>
      }
    >
      <div>{children}</div>
    </KitFold>
  )
}
