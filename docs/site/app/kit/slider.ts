/** Where a pill stands inside its track, in pixels. */
export type Place = { x: number; y: number; width: number; height: number }

const places = new Map<string, Place>()
const CHOSEN = ':scope > :is([aria-current], [aria-pressed="true"]), :scope > label:has(input:checked)'
const GLIDE = { duration: 250, easing: 'cubic-bezier(0.45, 0, 0.15, 1)' }

const at = ({ x, y }: Place): string => `translate(${x}px, ${y}px)`

/** The way from the old place to the new one in transform alone: the new width is stretched back to the old one. */
export function framesOf(from: Place, to: Place): Keyframe[] {
  return [{ transform: `${at(from)} scaleX(${from.width / to.width})` }, { transform: `${at(to)} scaleX(1)` }]
}

/** How far a track has to scroll so that the chosen item is seen, or where it already is. */
export function scrollTo({ x, width }: Place, scrolled: number, seen: number): number {
  return x >= scrolled && x + width <= scrolled + seen ? scrolled : x - (seen - width) / 2
}

const moved = (from: Place, to: Place): boolean =>
  from.x !== to.x || from.y !== to.y || from.width !== to.width

/** The ref of a track with a pill, which glides under the chosen item from where it last stood, on a new page too. */
export function slide(key: string) {
  return (track: HTMLElement | null): (() => void) | undefined => {
    const pill = track?.querySelector<HTMLElement>(':scope > .k-pill')
    if (!track || !pill) return undefined
    const place = (): void => {
      const chosen = track.querySelector<HTMLElement>(CHOSEN)
      if (!chosen?.offsetWidth) {
        delete track.dataset['slid']
        return
      }
      const { offsetLeft: x, offsetTop: y, offsetWidth: width, offsetHeight: height } = chosen
      const to = { x, y, width, height }
      const from = places.get(key)
      places.set(key, to)
      Object.assign(pill.style, { width: `${width}px`, height: `${height}px`, transform: at(to) })
      track.dataset['slid'] = ''
      track.scrollLeft = scrollTo(to, track.scrollLeft, track.clientWidth)
      if (from && moved(from, to) && !matchMedia('(prefers-reduced-motion: reduce)').matches)
        pill.animate(framesOf(from, to), GLIDE)
    }
    place()
    const choice = new MutationObserver(place)
    choice.observe(track, {
      attributeFilter: ['aria-current', 'aria-pressed'],
      childList: true,
      subtree: true,
    })
    const size = new ResizeObserver(place)
    size.observe(track)
    track.addEventListener('change', place)
    return () => {
      choice.disconnect()
      size.disconnect()
      track.removeEventListener('change', place)
    }
  }
}
