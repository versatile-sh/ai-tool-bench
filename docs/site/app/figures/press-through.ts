const movesPage = ({ effect }: Animation): boolean =>
  effect instanceof KeyframeEffect && Boolean(effect.pseudoElement?.startsWith('::view-transition'))

/** While a page hands over, a click lands on the page itself. This ends the move and gives the click to what is under it. */
export function pressThrough(page: HTMLElement | null): (() => void) | undefined {
  if (!page) return undefined
  const press = (event: MouseEvent): void => {
    if (event.target !== page || event.metaKey || event.ctrlKey || event.shiftKey) return
    const running = document.getAnimations().filter(movesPage)
    if (running.length === 0) return
    for (const animation of running) animation.finish()
    const { clientX, clientY } = event
    requestAnimationFrame(() =>
      requestAnimationFrame(() =>
        document
          .elementFromPoint(clientX, clientY)
          ?.closest<HTMLElement>('a, button, summary, label, input')
          ?.click(),
      ),
    )
  }
  page.addEventListener('click', press)
  return () => page.removeEventListener('click', press)
}
