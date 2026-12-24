import type { Pose } from '../../../src/gauge.ts'

/** How long the person takes to push the needle to its place, or to give up on one that holds. */
export const SWING = 300

/** The needle and the person at one moment. */
export type Swing = { angle: number; pose: Required<Omit<Pose, 'since'>> }

/** The angle of the needle for a measured change: 90 is no change, to the right of it is a saving. */
export const angleOf = (change: number): number => 90 + Math.min(100, Math.max(-100, -change)) / 2

/** Where both rest; on a change that is not proven the person leans into a needle that stays at the start. */
export const restOf = (to: number, proven: boolean): Swing => ({
  angle: to,
  pose: { stride: 0, strain: proven ? 0 : 1 },
})

/** The moment `ms` after a pick on the way from `from` to the rest: the person steps, and shakes what holds. */
export function swingAt(ms: number, from: Swing, to: number, proven: boolean): Swing {
  if (ms >= SWING) return restOf(to, proven)
  const part = Math.max(0, ms / SWING)
  const shake = proven ? 0 : 7 * (1 - part) * Math.sin(part * 4 * Math.PI)
  const strain = from.pose.strain + (restOf(to, proven).pose.strain - from.pose.strain) * part
  const stride = part < 1 ? Math.sin(part * 4 * Math.PI) * Math.min(1, Math.abs(to - from.angle) / 30) : 0
  return { angle: from.angle + (to - from.angle) * (1 - (1 - part) ** 3) + shake, pose: { stride, strain } }
}
