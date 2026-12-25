import type { CSSProperties, ReactNode } from 'react'
import type { Tone } from './state.tsx'
import { vars } from './vars.ts'
import './motion.css'

/** A panel that opens and closes in height while its content fades. A `<details>`, so it works without script. */
export function Fold({
  title,
  note,
  side,
  open,
  id,
  name,
  children,
}: {
  title: ReactNode
  note?: ReactNode
  /** What stands at the right end of the row: a state, a number. */
  side?: ReactNode
  open?: boolean
  id?: string
  /** Folds with the same name close each other. */
  name?: string
  children: ReactNode
}) {
  return (
    <details className="k-fold" id={id} name={name} open={open}>
      <summary>
        <svg viewBox="0 0 16 16" aria-hidden="true" focusable="false">
          <path d="m6 3.5 4.5 4.5L6 12.5" />
        </svg>
        <span className="k-fold-title">{title}</span>
        {note && <span className="k-fold-note">{note}</span>}
        {side && <span className="k-fold-side">{side}</span>}
      </summary>
      <div className="k-fold-body">
        <div>{children}</div>
      </div>
    </details>
  )
}

const named = (group: string, key: string): CSSProperties => ({
  viewTransitionName: `${group}-${key.replace(/[^\p{L}\p{N}_-]/gu, '-')}`,
  viewTransitionClass: `k-${group}`,
})

/** Lets one row of a list glide to its new place. Give it as `style` to every row, and `viewTransition` to the link that reorders. */
export const glide = (key: string): CSSProperties => named('glide', key)

/** Keeps a track with a pill out of the change of page, so that its own pill alone is seen to move. */
export const sliding = (key: string): CSSProperties => named('track', key)

/** Marks the part of a page that another address replaces, so that it leaves before the next one arrives. */
export const turning = (path: string): CSSProperties => named('page', path)

/** The element itself, or the next one around it that has a box: a watcher never sees `display: contents`. */
export function withBox<One extends { parentElement: One | null }>(
  element: One,
  displayOf: (one: One) => string,
): One {
  let found = element
  while (found.parentElement && displayOf(found) === 'contents') found = found.parentElement
  return found
}

/** Holds the growth of a bar below the screen until it is first seen. Give it as `ref` to anything with the class `k-grow`. */
export function whenSeen(node: Element | null): (() => void) | undefined {
  if (!node || node.getBoundingClientRect().top < window.innerHeight) return undefined
  const watcher = new IntersectionObserver(([entry]) => {
    if (!entry?.isIntersecting) return
    node.removeAttribute('data-unseen')
    watcher.disconnect()
  })
  node.setAttribute('data-unseen', '')
  watcher.observe(withBox(node.parentElement ?? node, (one) => getComputedStyle(one).display))
  return () => watcher.disconnect()
}

/** Eases a box to its new height when its content is swapped or another part of it gets `data-open`, so that late content never jumps. Give it as `ref`. */
export function easeHeight(node: HTMLElement | null): (() => void) | undefined {
  if (!node) return undefined
  let last = node.offsetHeight
  let easing: Animation | undefined
  const watcher = new MutationObserver(() => {
    const from = easing?.playState === 'running' ? node.offsetHeight : last
    easing?.cancel()
    last = node.offsetHeight
    if (!from || last === from || window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
    easing = node.animate([{ height: `${from}px` }, { height: `${last}px` }], {
      duration: 260,
      easing: 'cubic-bezier(0.33, 1, 0.68, 1)',
    })
  })
  watcher.observe(node, { childList: true, subtree: true, attributeFilter: ['data-open'] })
  return () => watcher.disconnect()
}

/** A bar that grows from zero when it is first seen. `share` is its length in percent; without a state it takes the colour of the tool around it. */
export function Bar({ share, is }: { share: number; is?: Tone | 'without' }) {
  return (
    <span className="k-bar" data-tone={is} aria-hidden="true">
      <i
        className="k-grow"
        ref={whenSeen}
        style={vars({ '--share': `${Math.max(0, Math.min(100, share))}%` })}
      />
    </span>
  )
}
