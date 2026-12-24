import { useEffect, useRef, useState } from 'react'
import { restOf, swingAt, type Swing } from './swing.ts'

/** Takes the needle and the person to a new rest, frame by frame; at once when motion is not wanted. */
export function useSwing(to: number, proven: boolean): Swing {
  const [swing, setSwing] = useState(() => restOf(to, proven))
  const now = useRef(swing)
  useEffect(() => {
    const from = now.current
    const rest = restOf(to, proven)
    if (from.angle === rest.angle && from.pose.strain === rest.pose.strain) return undefined
    const show = (next: Swing) => {
      now.current = next
      setSwing(next)
    }
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    let start: number | undefined
    let frame = requestAnimationFrame(function step(time) {
      start ??= time
      const next = still ? rest : swingAt(time - start, from, to, proven)
      show(next)
      if (next.angle !== rest.angle || next.pose.stride !== 0) frame = requestAnimationFrame(step)
    })
    return () => cancelAnimationFrame(frame)
  }, [to, proven])
  return swing
}
