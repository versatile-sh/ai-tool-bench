import { dice, rows, same } from './program.mjs'

const file = (text, title = 'main') => ({ files: { 'settings.txt': text }, args: ['settings.txt', title] })
const company = (seed, sections, names) => {
  const roll = dice(seed)
  return Array.from({ length: sections }, (_, s) => `[s${s}]\n` + rows(2 + roll(9), () => {
    if (s > 0 && roll(4) === 0) return `use s${roll(s)}`
    const n = 1 + roll(names - 1)
    return `name${n} = ${['x', `${n}`, `\${name${roll(n)}}-\${name${roll(n)}}`, '${nobody}', '${open'][roll(5)]}${roll(9)}`
  })).join('\n')
}

const inputs = {
  namesThatAreSetTwice: () => file('[other]\n' + rows(90000, (i) => `name${100000 + i} = ${i}`) + '[main]\na = 1\n'),
  sectionsThatAreUsedOnManyWays: () => file('[s0]\na = 1\n[t0]\nb = 2\n' + rows(40, (i) => `[s${i + 1}]\nuse s${i}\nuse t${i}\nx${i} = 1\n[t${i + 1}]\nuse s${i}\nuse t${i}\ny${i} = \${x${i}}`) + '[main]\nuse s40\nuse t40\n'),
  valuesThatAreMadeOfOthers: () => file('[main]\nv0 = ab\n' + rows(34, (i) => `v${i + 1} = \${v${i}}\${v${i}}`)),
  bringingTheNamesInOrder: () => file(rows(1600, (s) => `[s${s}]\n` + rows(60, (i) => `n${900000 - s * 60 - i} = 1`)) + '[main]\n' + rows(1600, (s) => `use s${s}`)),
  aNormalFile: () => file(company(1, 60, 70), 's59'),
  aSmallFile: () => file(company(2, 9, 12), 's8'),
  theLastOneWins: () => file('[a]\nx = 1\ny = a\n[b]\nx = 2\ny = b\nx = 3\n[main]\nz = ${x}${y}${\nuse b\nuse a\ny = own\ny = ${x}!\nuse b\n'),
  onlyOneSection: () => file('[main]\n'),
}

export const namesThatAreSetTwice = () => same('namesThatAreSetTwice', inputs.namesThatAreSetTwice())
export const sectionsThatAreUsedOnManyWays = () => same('sectionsThatAreUsedOnManyWays', inputs.sectionsThatAreUsedOnManyWays())
export const valuesThatAreMadeOfOthers = () => same('valuesThatAreMadeOfOthers', inputs.valuesThatAreMadeOfOthers())
export const bringingTheNamesInOrder = () => same('bringingTheNamesInOrder', inputs.bringingTheNamesInOrder())
export const aNormalFile = () => same('aNormalFile', inputs.aNormalFile())
export const aSmallFile = () => same('aSmallFile', inputs.aSmallFile())
export const theLastOneWins = () => same('theLastOneWins', inputs.theLastOneWins())
export const onlyOneSection = () => same('onlyOneSection', inputs.onlyOneSection())
