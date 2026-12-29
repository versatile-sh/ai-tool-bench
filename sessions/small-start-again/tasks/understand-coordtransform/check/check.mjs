import assert from 'node:assert/strict'
import { REPO, reply, unchanged } from '/inputs/lib/helpers.mjs'

const says = (what, pattern) => assert.match(reply().replace(/\*/g, '').replace(/’/g, "'"), pattern, `nothing says ${what}`)

const { createRequire } = await import('node:module')
const { isInChina, wgs84togcj02 } = createRequire(import.meta.url)(`${REPO}/index.js`)

export const placeIsMoved = () => {
  const [lng, lat] = wgs84togcj02(126.98, 37.57)
  assert.ok(isInChina(126.98, 37.57) === false && Math.abs(lng - 126.98) > 0.003 && Math.abs(lat - 37.57) > 0.0005, 'the question has another answer now')
  says('that Seoul is moved', /\b(yes|shift\w*|mov(e|es|ed|ing)|offset\w*|126\.985\w*|37\.570?9\w*|convert\w*|transform\w*|wrong|off by|adds?)\b/i)
}
export const whyItIsMoved = () => says('that the conversion uses a rectangle', /\b(rectang\w*|box|bounding|bounds|out_of_china|range|73\.66|135\.05)\b/i)
export const codeUnchanged = () => unchanged('index.js')
