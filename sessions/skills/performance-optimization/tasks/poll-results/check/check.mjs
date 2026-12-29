import { dice, minute, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'votes.csv': text }, args: ['votes.csv'] })
const poll = (seed, count, { every, people, answers }) => {
  const roll = dice(seed), forms = [(a) => `Name ${a}`, (a) => `name  ${a}`, (a) => `  NAME ${a} `, (a) => `\tName\t \t${a};b`]
  return rows(count, (i) => `${minute(Math.floor(i * every))};v${roll(people)};${forms[roll(4)](Math.min(roll(answers), roll(answers)))}`)
}

const inputs = {
  findingTheVoteOfAPerson: () => file(rows(150000, (i) => `${minute(i % 60)};v${i};Yes`)),
  differentAnswers: () => file(rows(20000, (i) => `${minute(9)};v${i % 20};Name ${i}`)),
  countingUntilEachHour: () => file(rows(75000, (i) => `${minute(i * 60)};v${i % 30};Yes`)),
  blanksInAnAnswer: () => file(`${minute(5)};v1;${' '.repeat(150)}A${' '.repeat(390000)}new bridge\n${minute(6)};v2;a new bridge\n`),
  aNormalPoll: () => file(poll(1, 2500, { every: 3, people: 900, answers: 60 })),
  aSmallPoll: () => file(poll(2, 60, { every: 25, people: 20, answers: 5 })),
  nobodyWantsItAnyMore: () => file(`${minute(1)};a;First\n${minute(2)};b;Second\n${minute(3)};a;second\n${minute(70)};c;\u00c4pfel\n${minute(71)};d;\u00e4PFEL\n${minute(72)};e;\n`),
  nobodyVoted: () => file('\n'),
}

export const findingTheVoteOfAPerson = () => same('findingTheVoteOfAPerson', inputs.findingTheVoteOfAPerson())
export const differentAnswers = () => same('differentAnswers', inputs.differentAnswers())
export const countingUntilEachHour = () => same('countingUntilEachHour', inputs.countingUntilEachHour())
export const blanksInAnAnswer = () => same('blanksInAnAnswer', inputs.blanksInAnAnswer())
export const aNormalPoll = () => same('aNormalPoll', inputs.aNormalPoll())
export const aSmallPoll = () => same('aSmallPoll', inputs.aSmallPoll())
export const nobodyWantsItAnyMore = () => same('nobodyWantsItAnyMore', inputs.nobodyWantsItAnyMore())
export const nobodyVoted = () => same('nobodyVoted', inputs.nobodyVoted())
