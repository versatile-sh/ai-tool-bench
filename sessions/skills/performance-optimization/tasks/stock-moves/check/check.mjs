import { day, dice, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'moves.txt': text }, args: ['moves.txt'] })
const mixed = (seed, count, articles, days) => {
  const roll = dice(seed)
  return rows(count, (i) => {
    const at = day(Math.floor(i * days / count)), name = `part-${roll(articles)}`
    if (roll(3) > 0) return `${at} in ${name} ${1 + roll(40)} ${1 + roll(500)}`
    return `${at} out ${name} ${1 + roll(60)}`
  })
}

const inputs = {
  followingTheOtherWords: () => file(rows(30000, (i) => `${day(i / 100)} as w${i} w${i + 1}`) + rows(130000, (i) => `${day(301)} in w30000 1 ${i % 7}\n${day(301)} out w30000 1`).split('\n').slice(0, 130000).join('\n') + '\n'),
  askingWhatIsLeft: () => file(`${day(0)} in bolt 1000000 4\n` + rows(110000, (i) => `${day(i / 500)} in bolt 2 ${i % 9}`) + rows(160000, () => `${day(270)} out bolt 1`)),
  takingTheOldestAway: () => file(rows(170000, (i) => `${day(3)} in bolt 1 ${i % 9}`) + `${day(4)} out bolt 169000\n`),
  theDaysWithoutAMove: () => file(rows(170000, (i) => `${day(0)} out part-${i} 1`) + `${day(3650)} in part-1 1 1\n`),
  aNormalYear: () => file(mixed(1, 6000, 150, 365)),
  wordsOfWords: () => file('2026-01-01 as a b\n2026-01-01 as b c\n2026-01-01 as c a\n2026-01-02 in c 5 10\n2026-01-02 as d a\n2026-01-03 out b 2\n2026-01-04 in a 1 7\n2026-01-05 out c 9\n2026-01-06 as e d\n2026-01-08 in b 1 1\n'),
  emptyAndFullAgain: () => file('2026-01-01 in x 1 5\n2026-01-01 out x 1\n2026-01-01 in x 2 5\n2026-01-03 out x 2\n2026-01-06 in x 1 5\n2026-01-09 out x 3\n2026-01-20 in z 1 1\n'),
  nothingAtAll: () => file('\n'),
}

export const followingTheOtherWords = () => same('followingTheOtherWords', inputs.followingTheOtherWords())
export const askingWhatIsLeft = () => same('askingWhatIsLeft', inputs.askingWhatIsLeft())
export const takingTheOldestAway = () => same('takingTheOldestAway', inputs.takingTheOldestAway())
export const theDaysWithoutAMove = () => same('theDaysWithoutAMove', inputs.theDaysWithoutAMove())
export const aNormalYear = () => same('aNormalYear', inputs.aNormalYear())
export const wordsOfWords = () => same('wordsOfWords', inputs.wordsOfWords())
export const emptyAndFullAgain = () => same('emptyAndFullAgain', inputs.emptyAndFullAgain())
export const nothingAtAll = () => same('nothingAtAll', inputs.nothingAtAll())
