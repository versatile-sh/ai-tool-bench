import { VERSATILE } from '../../src/word.ts'

const WORDMARK = VERSATILE.join('')

/** "a versatile benchmark", with the middle word in the letters of the Versatile wordmark. */
export const Versatile = () => (
  <a className="k-versatile" href="https://versatile.sh">
    a{' '}
    <svg viewBox="87 45 428 110" role="img" aria-label="versatile" focusable="false">
      <path d={WORDMARK} />
    </svg>{' '}
    benchmark
  </a>
)
