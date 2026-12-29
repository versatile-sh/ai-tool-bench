import { dice, rows, same } from './program.mjs'

const files = (terms, text) => ({ files: { 'terms.txt': terms, 'contract.txt': text }, args: ['terms.txt', 'contract.txt'] })
const contract = (seed, count, terms) => {
  const roll = dice(seed), signs = [' ', ' ', ' ', ', ', '\n', ' (', ') ', '\n(', '\n\n', '-']
  const text = Array.from({ length: count }, () => `${['Term', 'the', 'Name', 'is', 'T'][roll(5)]}${roll(3) ? '' : roll(terms)}${signs[roll(10)]}`).join('')
  return files(rows(terms, (i) => (i % 4 ? `Term${i}` : `Term${i} the`)) + 'T T\nthe\n', text)
}

const inputs = {
  lookingForTheTerms: () => files(rows(20000, (i) => `Term${i}`), 'the supplier brings it. '.repeat(20000)),
  theLineOfAPlace: () => files(rows(9, (i) => `Term${i}`), rows(500000, () => 'a b') + rows(1500, () => 'x (')),
  strangersThatWereNamedBefore: () => files('Price\n', rows(1, () => `the ${Array.from({ length: 90000 }, (_, i) => `N${100000 + i}`).join(' ')}`)),
  bracketsThatNeverClose: () => files('Price\n', '('.repeat(3000) + ' the price '.repeat(200000)),
  aNormalContract: () => contract(1, 3000, 60),
  aSmallContract: () => contract(2, 120, 8),
  signsAtTheBorder: () => files('Tür\nA A\n--\nA A A\n', '\u00abT\u00fcr A A A A\r\n (T\u00fcr) Ende)(\r\n\u00c4rger T\u00fcren \u{1F600} Ort'),
  anEmptyContract: () => files('A\n', ''),
}

export const lookingForTheTerms = () => same('lookingForTheTerms', inputs.lookingForTheTerms())
export const theLineOfAPlace = () => same('theLineOfAPlace', inputs.theLineOfAPlace())
export const strangersThatWereNamedBefore = () => same('strangersThatWereNamedBefore', inputs.strangersThatWereNamedBefore())
export const bracketsThatNeverClose = () => same('bracketsThatNeverClose', inputs.bracketsThatNeverClose())
export const aNormalContract = () => same('aNormalContract', inputs.aNormalContract())
export const aSmallContract = () => same('aSmallContract', inputs.aSmallContract())
export const signsAtTheBorder = () => same('signsAtTheBorder', inputs.signsAtTheBorder())
export const anEmptyContract = () => same('anEmptyContract', inputs.anEmptyContract())
