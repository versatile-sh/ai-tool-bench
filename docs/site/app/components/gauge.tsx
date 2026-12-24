import { GAUGE, gaugeAt, type Pose } from '../../src/gauge.ts'
import '../styles/gauge.css'

/** The gauge without the person, small. The needle leaves the middle only for a change that is proven. */
export function SmallGauge({ at = 90, still = false }: { at?: number; still?: boolean }) {
  const { ticks, needle, centre } = gaugeAt(at, { since: 90 })
  return (
    <svg
      className="gauge gauge-small"
      viewBox={GAUGE.viewBox}
      data-still={still || undefined}
      aria-hidden="true"
      focusable="false"
    >
      <g className="gauge-ticks" strokeWidth={GAUGE.tick}>
        {ticks.map(({ path, passed }) => (
          <path key={path} d={path} data-passed={(passed && !still) || undefined} />
        ))}
      </g>
      <path className="gauge-needle" d={needle} />
      <circle className="gauge-hole" cx={centre[0]} cy={centre[1]} r={GAUGE.hole} />
    </svg>
  )
}

/** The logo: a person who pushes the needle of a gauge. `at` is the angle of the needle, 90 stands upright. */
export function Gauge({ at = 68, pose, label }: { at?: number; pose?: Pose; label?: string }) {
  const { ticks, needle, centre, head, limbs } = gaugeAt(at, pose)
  return (
    <svg
      className="gauge"
      viewBox={GAUGE.viewBox}
      {...(label ? { role: 'img', 'aria-label': label } : { 'aria-hidden': true })}
    >
      <g className="gauge-ticks" strokeWidth={GAUGE.tick}>
        {ticks.map(({ path, passed }) => (
          <path key={path} d={path} data-passed={passed || undefined} />
        ))}
      </g>
      <path className="gauge-needle" d={needle} />
      <circle className="gauge-hole" cx={centre[0]} cy={centre[1]} r={GAUGE.hole} />
      <g className="gauge-person">
        <circle cx={head[0]} cy={head[1]} r={GAUGE.head} />
        {limbs.map(({ path, width }, index) => (
          <path key={index} d={path} strokeWidth={width} />
        ))}
      </g>
    </svg>
  )
}
