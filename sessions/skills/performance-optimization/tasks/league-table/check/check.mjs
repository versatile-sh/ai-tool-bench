import { dice, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'matches.txt': text }, args: ['matches.txt'] })
const league = (seed, count, teams, days, players) => {
  const roll = dice(seed)
  return rows(count, (i) => {
    const home = roll(teams), away = (home + 1 + roll(teams - 1)) % teams, goals = [roll(4), roll(4)]
    const who = Array.from({ length: goals[0] + goals[1] }, () => `P ${roll(players)} 1`).join(', ')
    return `${Math.floor(i * days / count) + (roll(6) ? 0 : roll(5))};T${home};T${away};${goals.join(':')};${who}`
  })
}

const inputs = {
  bringingTheMatchesInOrder: () => file(rows(150000, (i) => `${20 - Math.floor(i / 7500)};T${i % 700};T${(i + 1) % 700};1:0;`)),
  whoWasFirstAfterEachDay: () => file(rows(24000, (i) => `${i};T${i % 6};T${(i * 5 + 1) % 6 === i % 6 ? (i + 1) % 6 : (i * 5 + 1) % 6};${i % 3}:${i % 2};`)),
  theLongestTimeWithoutALoss: () => file(rows(100000, () => '1;Kings;Ghosts;1:1;')),
  addingUpTheGoalsOfAScorer: () => file(rows(3000, (i) => `1;T${i % 90};T${(i + 1) % 90};50:0;${Array.from({ length: 50 }, (_, k) => `P${(i * 50 + k) % 90000} 1`).join(', ')}`)),
  aNormalLeague: () => file(league(1, 900, 18, 150, 200)),
  aSmallLeague: () => file(league(2, 40, 4, 20, 9)),
  theSameDayTwice: () => file('3;A;B;1:0;x 1\n1;A;B;0:1;y y 1\n3;B;A;1:0;y y 1\n1;C;A;0:0;\n-2;C;B;2:2;x 2,y y 2\n'),
  noMatches: () => file('\n'),
}

export const bringingTheMatchesInOrder = () => same('bringingTheMatchesInOrder', inputs.bringingTheMatchesInOrder())
export const whoWasFirstAfterEachDay = () => same('whoWasFirstAfterEachDay', inputs.whoWasFirstAfterEachDay())
export const theLongestTimeWithoutALoss = () => same('theLongestTimeWithoutALoss', inputs.theLongestTimeWithoutALoss())
export const addingUpTheGoalsOfAScorer = () => same('addingUpTheGoalsOfAScorer', inputs.addingUpTheGoalsOfAScorer())
export const aNormalLeague = () => same('aNormalLeague', inputs.aNormalLeague())
export const aSmallLeague = () => same('aSmallLeague', inputs.aSmallLeague())
export const theSameDayTwice = () => same('theSameDayTwice', inputs.theSameDayTwice())
export const noMatches = () => same('noMatches', inputs.noMatches())
