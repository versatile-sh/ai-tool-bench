import { useRef, useState, type MouseEvent, type PointerEvent } from 'react'

/**
 * Which tool a reader is looking at. A pointer and the keyboard pick by passing over a mark; a finger picks with
 * the first tap and follows the link with the second.
 */
export function usePick() {
  const [picked, setPicked] = useState<string>()
  const finger = useRef(false)
  const on = (tool: string) => ({
    onPointerDown: (event: PointerEvent) => {
      finger.current = event.pointerType === 'touch'
    },
    onPointerEnter: (event: PointerEvent) => {
      if (event.pointerType === 'mouse') setPicked(tool)
    },
    onFocus: () => {
      if (!finger.current) setPicked(tool)
    },
    onBlur: () => {
      finger.current = false
    },
    onClick: (event: MouseEvent) => {
      if (!finger.current || picked === tool) return
      event.preventDefault()
      setPicked(tool)
    },
  })
  return { picked, pick: setPicked, on }
}

export type Picking = ReturnType<typeof usePick>
