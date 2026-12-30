import type { ReactNode } from 'react'
import { Fold } from '../../figures/fold.tsx'

/** A line that opens more words on demand. They are in the page from the start, so a search finds them. */
export const More = ({ title, children }: { title: ReactNode; children: ReactNode }) => (
  <Fold title={title}>
    <div className="how-more">{children}</div>
  </Fold>
)
