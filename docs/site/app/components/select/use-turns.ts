import { useCallback, useState } from 'react'

/** Shows one example after the other while the picture is on the screen, until somebody touches it. */
export function useTurns(ids: string[]) {
  const [picked, setPicked] = useState(ids[0])
  const [seen, setSeen] = useState(false)
  const [touched, setTouched] = useState(false)
  const watch = useCallback((node: Element | null) => {
    if (!node) return undefined
    const watcher = new IntersectionObserver(([entry]) => setSeen(entry?.isIntersecting ?? false))
    watcher.observe(node)
    return () => watcher.disconnect()
  }, [])
  return {
    picked,
    moves: seen && !touched && ids.length > 1,
    watch,
    touch: () => setTouched(true),
    pick: (id: string) => {
      setTouched(true)
      setPicked(id)
    },
    next: () => setPicked(ids[(ids.indexOf(picked ?? '') + 1) % ids.length]),
  }
}
