import { dice, rows, same } from './program.mjs'

const files = (words, book) => ({ files: { 'words.txt': words, 'book.txt': book }, args: ['words.txt', 'book.txt'] })
const novel = (seed, pages, words, vocabulary) => {
  const roll = dice(seed), signs = [' ', ' ', ' ', '\n', '\n\n', ', ', '. ', '  ']
  return Array.from({ length: pages }, () => Array.from({ length: words }, () => `${roll(9) ? 'w' : 'W'}${Math.min(roll(vocabulary), roll(vocabulary))}${signs[roll(8)]}`).join('')).join('\n===\n')
}

const inputs = {
  lookingForTheWords: () => files(rows(40000, (i) => `name${i}`), rows(20000, (i) => `Then name${i * 2} came.\n===`)),
  writingThePathOfAWord: () => files(rows(60000, (i) => (i ? `street${i} > street${i - 1}` : 'street0')), 'Only street59999 is here.\n'),
  writingTheNumbersOfThePages: () => files('sea\n', rows(150000, () => 'sea\n===\n===')),
  settingAParagraphInLines: () => files('sea\n', rows(24000, () => 'a b c d e f g h i j k')),
  aNormalBook: () => files(rows(120, (i) => (i % 3 ? `w${i} > w${i - 1}` : i % 2 ? `w${i} w${i + 1}` : `W${i}`)), novel(1, 40, 250, 200)),
  aThinBook: () => files('w1\nw2 > w1\nW2\nw3 > w4\nw4 > w3\n', novel(2, 9, 60, 12)),
  wordsAndSigns: () => files("Tür > Haus\nHaus\nO'Neill\nart\n  \n> x\n", "Die TÜR im Haus. O'neill, party art-house\n\n" + 'ü'.repeat(70) + ' x ' + 'y'.repeat(58) + ' z\n===\n===\nart\n'),
  anEmptyBook: () => files('', ''),
}

export const lookingForTheWords = () => same('lookingForTheWords', inputs.lookingForTheWords())
export const writingThePathOfAWord = () => same('writingThePathOfAWord', inputs.writingThePathOfAWord())
export const writingTheNumbersOfThePages = () => same('writingTheNumbersOfThePages', inputs.writingTheNumbersOfThePages())
export const settingAParagraphInLines = () => same('settingAParagraphInLines', inputs.settingAParagraphInLines())
export const aNormalBook = () => same('aNormalBook', inputs.aNormalBook())
export const aThinBook = () => same('aThinBook', inputs.aThinBook())
export const wordsAndSigns = () => same('wordsAndSigns', inputs.wordsAndSigns())
export const anEmptyBook = () => same('anEmptyBook', inputs.anEmptyBook())
