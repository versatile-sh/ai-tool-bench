import { dice, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'people.txt': text }, args: ['people.txt'] })
const village = (seed, count, back, twice) => {
  const roll = dice(seed)
  return rows(count, (i) => {
    const near = () => `I${Math.max(0, i - 1 - roll(back))}`, parents = i < 4 ? [] : Array.from({ length: roll(3) }, near)
    return `I${i} | Name ${i % 97} | ${1700 + Math.floor(i / twice)} | ${[...new Set(parents)].join(' ')}`
  })
}

const inputs = {
  findingAParent: () => file(rows(200000, (i) => `ORPH-${i} | N${i} | ${1800 + i % 9} | ${i % 2 ? `ORPH-${i - 1}` : ''}`)),
  ancestorsOnManyWays: () => file(rows(140, (i) => `I${i} | N${i} | ${1800 + i} | ${i < 2 ? '' : `I${i - i % 2 - 2} I${i - i % 2 - 1}`}`)),
  walkingToTheHeadOfAFamily: () => file(rows(100000, (i) => `I${i} | N${i} | 1800 | `) + rows(99999, (i) => `K${i} | K | 1801 | I${99998 - i} I${99999 - i}`)),
  childrenOfTheSameParents: () => file('A | A | 1700 |\nB | B | 1700 |\n' + rows(195000, (i) => `I${i} | N | ${1720 + i} | A B`)),
  aNormalBook: () => file(village(1, 1500, 30, 9)),
  aSmallVillage: () => file(village(2, 300, 5, 4)),
  parentsInAnotherOrder: () => file('A | A | 1700 |\nB | B | 1700 |\nC | C | 1700 |\n' + rows(12, (i) => `I${i} | N${i} | 1720 | ${['A B', 'B A', 'A C', 'A'][i % 4]}`)),
  nobody: () => file('\n'),
}

export const findingAParent = () => same('findingAParent', inputs.findingAParent())
export const ancestorsOnManyWays = () => same('ancestorsOnManyWays', inputs.ancestorsOnManyWays())
export const walkingToTheHeadOfAFamily = () => same('walkingToTheHeadOfAFamily', inputs.walkingToTheHeadOfAFamily())
export const childrenOfTheSameParents = () => same('childrenOfTheSameParents', inputs.childrenOfTheSameParents())
export const aNormalBook = () => same('aNormalBook', inputs.aNormalBook())
export const aSmallVillage = () => same('aSmallVillage', inputs.aSmallVillage())
export const parentsInAnotherOrder = () => same('parentsInAnotherOrder', inputs.parentsInAnotherOrder())
export const nobody = () => same('nobody', inputs.nobody())
