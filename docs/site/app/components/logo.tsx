import { LETTERS, WORD } from '../../src/word.ts'

/** The name of the site in its own letters, so that it needs no font. */
export function Word() {
  return (
    <svg className="word" viewBox={WORD} role="img" aria-label="bench" fillRule="evenodd">
      {LETTERS.map(([x, shape]) => (
        <path key={x} d={shape} transform={`translate(${x} 0)`} />
      ))}
    </svg>
  )
}
