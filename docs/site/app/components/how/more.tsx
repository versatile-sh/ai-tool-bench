import type { ReactNode } from 'react'

/** A line that opens more words on demand. They are in the page from the start, so a search finds them. */
export function More({ title, children }: { title: ReactNode; children: ReactNode }) {
  return (
    <details className="how-more">
      <summary>
        <svg viewBox="0 0 16 16" aria-hidden="true" focusable="false">
          <path d="m6 3.5 4.5 4.5L6 12.5" fill="none" stroke="currentColor" strokeWidth="1.75" />
        </svg>
        {title}
      </summary>
      <div>{children}</div>
    </details>
  )
}
