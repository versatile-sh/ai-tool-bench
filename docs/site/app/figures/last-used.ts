const MOVES = new Set(['Tab', 'ArrowLeft', 'ArrowRight', 'ArrowUp', 'ArrowDown', 'Home', 'End'])

/** Marks the page while a pointer was used last, so that the focus ring shows to those who use the keys. */
export function lastUsed(page: HTMLElement | null): (() => void) | undefined {
  if (!page) return undefined
  const pointer = (): void => {
    page.dataset['pointer'] = ''
  }
  const key = (event: KeyboardEvent): void => {
    if (MOVES.has(event.key)) delete page.dataset['pointer']
  }
  addEventListener('pointerdown', pointer, true)
  addEventListener('keydown', key, true)
  return () => {
    removeEventListener('pointerdown', pointer, true)
    removeEventListener('keydown', key, true)
  }
}
