type Point = readonly [number, number]

export type Tick = { path: string; passed: boolean }
export type Limb = { path: string; width: number }

/** A half-round gauge as paths: its ticks, the needle, and the person whose hands push the needle. */
export type GaugeDrawing = {
  centre: Point
  needle: string
  ticks: Tick[]
  head: Point
  hands: [Point, Point]
  feet: [Point, Point]
  limbs: Limb[]
}

/** The size of the drawing, and how the parts of the person are sized. */
export const GAUGE = { viewBox: '0 0 140 76', tick: 3.4, head: 5.3, hole: 2.5 } as const

const CENTRE: Point = [70, 66]
const NEEDLE = { length: 48, base: 7.2, tip: 1.7 }
const TICKS = { count: 13, step: 15, inner: 57, long: 54, outer: 63 }
const GROUND = 63.6
const HAND = 1.2

const radians = (degrees: number): number => (degrees * Math.PI) / 180
const short = (value: number): number => Math.round(value * 100) / 100
const write = ([x, y]: Point): string => `${short(x)} ${short(y)}`
const move = ([x, y]: Point, [a, b]: Point, by = 1): Point => [x + a * by, y + b * by]
const around = ([x, y]: Point, radius: number, angle: number): Point => [
  x + radius * Math.cos(angle),
  y + radius * Math.sin(angle),
]
const line = (width: number, ...points: Point[]): Limb => ({ path: `M${points.map(write).join('L')}`, width })

const directionAt = (angle: number): Point => [-Math.cos(radians(angle)), -Math.sin(radians(angle))]

function needleAt(angle: number): string {
  const { length, base, tip } = NEEDLE
  const direction = directionAt(angle)
  const end = move(CENTRE, direction, length)
  const middle = Math.atan2(direction[1], direction[0])
  const side = Math.PI / 2 - Math.asin((base - tip) / length)
  return [
    `M${write(around(CENTRE, base, middle - side))}`,
    `L${write(around(end, tip, middle - side))}`,
    `A${tip} ${tip} 0 0 1 ${write(around(end, tip, middle + side))}`,
    `L${write(around(CENTRE, base, middle + side))}`,
    `A${base} ${base} 0 1 1 ${write(around(CENTRE, base, middle - side))}Z`,
  ].join('')
}

/** Where a hand rests on the left edge of the needle, `far` from its centre. */
function edgeAt(angle: number, far: number): Point {
  const { length, base, tip } = NEEDLE
  const half = base + (tip - base) * (far / length)
  const left: Point = [-Math.sin(radians(angle)), Math.cos(radians(angle))]
  return move(move(CENTRE, directionAt(angle), far), left, half + HAND)
}

/** A tick is passed when it lies left of the needle; counted `since` an angle, when it lies between the two. */
const passedBy = (own: number, angle: number, since?: number): boolean =>
  since === undefined
    ? own < angle - 4
    : (own - since) * (angle - since) >= 0 &&
      Math.abs(own - since) <= Math.max(0, Math.abs(angle - since) - 4)

const ticksAt = (angle: number, since?: number): Tick[] =>
  Array.from({ length: TICKS.count }, (_, index) => {
    const own = index * TICKS.step
    const direction = directionAt(own)
    const from = move(CENTRE, direction, index % 3 === 0 ? TICKS.long : TICKS.inner)
    return {
      path: `M${write(from)}L${write(move(CENTRE, direction, TICKS.outer))}`,
      passed: passedBy(own, angle, since),
    }
  })

/** How the person stands: `stride` lifts a leg, -1 to 1; `strain` leans into the needle; ticks are passed `since` an angle. */
export type Pose = { stride?: number; strain?: number; since?: number }

/** The drawing at one angle of the needle: 0 lies on the left, 90 stands upright, 180 lies on the right. */
export function gaugeAt(angle: number, { stride = 0, strain = 0, since }: Pose = {}): GaugeDrawing {
  const high = edgeAt(angle, 31)
  const low = edgeAt(angle, 24.5)
  const shoulder: Point = [high[0] - 12.2, Math.min(high[1] + 5.4, GROUND - 13) + 2.4 * strain]
  const elbow = move(shoulder, [6.4, 4.4])
  const hip = move(shoulder, [-9.4, 9.6 - 2.4 * strain])
  const back: Point = [hip[0] - 9.6 - 3.5 * strain + 4 * stride, GROUND - 3 * Math.max(0, stride)]
  const knee = move(hip, [9.8, 1.8])
  const front: Point = [knee[0] - 1.8 - 4 * stride, GROUND - 3 * Math.max(0, -stride)]
  return {
    centre: CENTRE,
    needle: needleAt(angle),
    ticks: ticksAt(angle, since),
    head: move(shoulder, [3.4 + 1.8 * strain, -11.6 + 1.4 * strain]),
    hands: [high, low],
    feet: [back, front],
    limbs: [
      line(7.6, shoulder, hip),
      line(5.2, hip, back),
      line(5.2, hip, knee, front),
      line(4.4, shoulder, high),
      line(4.4, shoulder, elbow, low),
    ],
  }
}

type Inks = { person: string; needle: string; quiet: string; ground: string }

/** The same drawing as one file, for places that cannot run the site: the README and the cards of links. */
export function gaugeFile(angle: number, { person, needle, quiet, ground }: Inks): string {
  const { ticks, needle: shape, centre, head, limbs } = gaugeAt(angle)
  const marks = ticks.map(({ path, passed }) => `<path d="${path}" stroke="${passed ? needle : quiet}"/>`)
  const body = limbs.map(({ path, width }) => `<path d="${path}" stroke-width="${width}"/>`)
  return [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="${GAUGE.viewBox}">`,
    `<g fill="none" stroke-width="${GAUGE.tick}" stroke-linecap="round">${marks.join('')}</g>`,
    `<path d="${shape}" fill="${needle}"/>`,
    `<circle cx="${centre[0]}" cy="${centre[1]}" r="${GAUGE.hole}" fill="${ground}"/>`,
    `<circle cx="${short(head[0])}" cy="${short(head[1])}" r="${GAUGE.head}" fill="${person}"/>`,
    `<g fill="none" stroke="${person}" stroke-linecap="round" stroke-linejoin="round">${body.join('')}</g>`,
    '</svg>\n',
  ].join('')
}
