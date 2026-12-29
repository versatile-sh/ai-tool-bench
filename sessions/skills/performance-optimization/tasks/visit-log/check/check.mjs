import { dice, minute, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'access.log': text }, args: ['access.log'] })
const surf = (seed, count, { every, people, pages }) => {
  const roll = dice(seed), marks = ['?utm_source=mail', '?month=2&utm_a=1&day=3', '#top', '?ref_x=1#a?b', '', '?day=3&month=2', '?utm=1&&x']
  return rows(count, (i) => `${minute(Math.floor(i * every))} v${roll(people)} /p${roll(pages)}${marks[roll(7)]} ${[200, 404, 301][roll(3)]} ${roll(900)}`)
}

const inputs = {
  findingTheVisitOfAVisitor: () => file(rows(150000, (i) => `${minute(i * 40)} v${i % 75000} /p 200 ${150000 - i}`)),
  visitsAtTheSameTime: () => file(rows(60000, (i) => `${minute(Math.floor(i / 2500))} v${i % 200} /p 200 ${60000 - i}`)),
  takingTheMarksOut: () => file(`${minute(0)} a /p?${Array.from({ length: 60000 }, (_, i) => `utm_${i % 90}=1`).join('&')}&day=1 200 5\n`),
  keepingTheSlowestAnswers: () => file(rows(200000, (i) => `${minute(i * 2)} v${i % 40} /p 200 ${i}`)),
  aNormalDay: () => file(surf(1, 4000, { every: 0.3, people: 400, pages: 60 })),
  peopleWhoComeAgain: () => file(surf(2, 900, { every: 7, people: 9, pages: 12 })),
  exactlyThirtyMinutes: () => file(rows(12, (i) => `${minute(i * 30)} a /p 200 7`) + rows(5, (i) => `${minute(400 + i * 31)} ${i % 2 ? 'a' : 'b'} /q 200 7`)),
  anEmptyLog: () => file('\n'),
}

export const findingTheVisitOfAVisitor = () => same('findingTheVisitOfAVisitor', inputs.findingTheVisitOfAVisitor())
export const visitsAtTheSameTime = () => same('visitsAtTheSameTime', inputs.visitsAtTheSameTime())
export const takingTheMarksOut = () => same('takingTheMarksOut', inputs.takingTheMarksOut())
export const keepingTheSlowestAnswers = () => same('keepingTheSlowestAnswers', inputs.keepingTheSlowestAnswers())
export const aNormalDay = () => same('aNormalDay', inputs.aNormalDay())
export const peopleWhoComeAgain = () => same('peopleWhoComeAgain', inputs.peopleWhoComeAgain())
export const exactlyThirtyMinutes = () => same('exactlyThirtyMinutes', inputs.exactlyThirtyMinutes())
export const anEmptyLog = () => same('anEmptyLog', inputs.anEmptyLog())
