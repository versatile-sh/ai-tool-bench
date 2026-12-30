import type { ReactNode } from 'react'
import { Clay, type ClayPiece } from '../kit/clay.tsx'
import { PageHead } from '../kit/page.tsx'

/** A page that has nothing to show but what happened: one piece, the words and the way out. */
export function Problem({
  piece,
  name,
  say,
  children,
}: {
  piece: ClayPiece
  name: ReactNode
  say?: ReactNode
  children?: ReactNode
}) {
  return (
    <div className="k-wide bench-lost">
      <Clay piece={piece} size="clamp(9rem, 22vw, 14rem)" first arrives />
      <PageHead name={name} say={say}>
        {children}
      </PageHead>
    </div>
  )
}
