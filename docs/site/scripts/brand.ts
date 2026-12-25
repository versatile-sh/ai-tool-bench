import { join } from 'node:path'
import { $ } from 'bun'
import { GAUGE, gaugeFile } from '../src/gauge.ts'
import { LETTERS } from '../src/word.ts'

const PINK = { fill: '#ffc4d4', light: '#ff6d9b', dark: '#ff7ca4' }
const INK = { light: '#111113', dark: '#fafafb' }
const QUIET = { light: '#c6c6cd', dark: '#4a4b52' }
const GROUND = { light: '#ffffff', dark: '#010101' }
const ANGLE = 68

const folder = process.argv[2] ?? join(import.meta.dir, '../public')
const letters = (fill: string) =>
  `<g fill="${fill}" fill-rule="evenodd">${LETTERS.map(
    ([x, shape]) => `<path d="${shape}" transform="translate(${x} 0)"/>`,
  ).join('')}</g>`

/** The person at the gauge with the word under it, for a light or a dark page. */
function logo(theme: 'light' | 'dark'): string {
  const inks = { person: INK[theme], needle: PINK[theme], quiet: QUIET[theme], ground: GROUND[theme] }
  const drawing = gaugeFile(ANGLE, inks).replace(/^<svg[^>]*>|<\/svg>\n$/g, '')
  const [, , width = '140'] = GAUGE.viewBox.split(' ')
  const middle = Number(width) / 2
  return [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${width} 100" role="img" aria-label="bench">`,
    drawing,
    `<g transform="translate(${middle} 80) scale(1.16) translate(-26.2 0)">${letters(INK[theme])}</g>`,
    '</svg>\n',
  ].join('')
}

/** The first letter alone on a tile in the pink of the pages, readable at the size of a browser tab. */
function icon(radius: number): string {
  const [, shape] = LETTERS[0] ?? [0, '']
  return [
    '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" role="img" aria-label="bench">',
    `<rect width="32" height="32" rx="${radius}" fill="${PINK.fill}"/>`,
    `<path fill="#111113" fill-rule="evenodd" transform="translate(6.9 2.9) scale(1.72)" d="${shape}"/>`,
    '</svg>\n',
  ].join('')
}

await Bun.write(join(folder, 'logo.svg'), logo('light'))
await Bun.write(join(folder, 'logo-dark.svg'), logo('dark'))
await Bun.write(join(folder, 'favicon.svg'), icon(7))

const square = Buffer.from(icon(0))
const round = Buffer.from(icon(7))
await $`rsvg-convert -w 180 -h 180 -o ${join(folder, 'apple-touch-icon.png')} < ${square}`
const sizes = await Promise.all(
  [16, 32, 48].map(async (size) => {
    const file = join(process.env.TMPDIR ?? '/tmp', `bench-icon-${size}.png`)
    await $`rsvg-convert -w ${size} -h ${size} -o ${file} < ${round}`
    return file
  }),
)
await $`magick ${sizes} ${join(folder, 'favicon.ico')}`
