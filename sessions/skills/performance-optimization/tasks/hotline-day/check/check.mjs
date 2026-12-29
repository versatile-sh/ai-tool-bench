import { dice, rows, same } from './program.mjs'

const file = (text, people = 3) => ({ files: { 'calls.txt': text }, args: ['calls.txt', String(people)] })
const talk = (seed, count, { every, numbers, most }) => {
  const roll = dice(seed), about = ['the oven', 'My DRYER stands still', 'heating and alarm and Heating', 'nothing', 'a washing  machine', 'the Washing Machine is loud, and nobody knows what to do']
  return rows(count, (i) => `${Math.floor(i * every)} n${roll(numbers)} ${roll(most)} ${about[roll(6)]}`)
}

const inputs = {
  findingSomebodyWhoIsFree: () => file(rows(130000, (i) => `${Math.floor(i / 100)} n${i} ${900 + i % 97} x`), 56000),
  callsOfTheSameNumber: () => file(rows(100000, (i) => `${Math.floor(i / 100)} alarm 0 x`)),
  cuttingALongText: () => file(`1 a 5 ${'\u{1F468}\u200D\u{1F469}\u200D\u{1F467}alarm heating fridge oven dryer washing machine '.repeat(3000)}\n`),
  lookingForAMachine: () => file(rows(4, () => '1 a 0 short') + `2 b 3 ${'nothing at all '.repeat(12000)}\n`),
  aNormalDay: () => file(talk(1, 900, { every: 0.8, numbers: 300, most: 9 }), 5),
  aBusyDay: () => file(talk(2, 300, { every: 0.2, numbers: 40, most: 30 }), 4),
  exactlyOneDay: () => file('0 a 1 \u{1F468}\u200D\u{1F469}\u200D\u{1F467}\u200D\u{1F466}'.concat('x'.repeat(50), '\n1440 a 1 oven\n2881 a 1 OVENS\n2881 a 0 \n')),
  noCalls: () => file('\n'),
}

export const findingSomebodyWhoIsFree = () => same('findingSomebodyWhoIsFree', inputs.findingSomebodyWhoIsFree())
export const callsOfTheSameNumber = () => same('callsOfTheSameNumber', inputs.callsOfTheSameNumber())
export const cuttingALongText = () => same('cuttingALongText', inputs.cuttingALongText())
export const lookingForAMachine = () => same('lookingForAMachine', inputs.lookingForAMachine())
export const aNormalDay = () => same('aNormalDay', inputs.aNormalDay())
export const aBusyDay = () => same('aBusyDay', inputs.aBusyDay())
export const exactlyOneDay = () => same('exactlyOneDay', inputs.exactlyOneDay())
export const noCalls = () => same('noCalls', inputs.noCalls())
