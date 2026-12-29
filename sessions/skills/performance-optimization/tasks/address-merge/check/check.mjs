import { dice, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'lists.txt': text }, args: ['lists.txt'] })
const club = (seed, count, people) => {
  const roll = dice(seed), domains = ['mail.example', 'work.example', 'mial.example', 'post.example', 'mai.example', 'club.example', 'pst.example', 'x.example', 'clubb.example']
  return rows(count, () => {
    const mails = Array.from({ length: 1 + roll(3) }, () => `${roll(2) ? 'P' : 'p'}${roll(people)}@${domains[Math.min(roll(9), roll(9))]}`)
    return `group ${roll(12)} | Name ${roll(people)} | ${mails.join(', ')} | ${roll(4) ? '' : `0${roll(people)} 55-${roll(3)}, 0${roll(people)}`}`
  })
}
const long = 'a-long-name-of-a-company-with-many-people-and-with-many-more-letters-than-the-others-have'

const inputs = {
  theSameNumberTwiceInOneLine: () => file(`office | Office | office@club.example | ${Array.from({ length: 110000 }, (_, i) => `0171 ${100000 + (i * 7919) % 110000}`).join(', ')}\n`),
  theFirstLineOfAPerson: () => file(rows(100000, (i) => `choir | N${i} | | 1${200000 - i}`) + rows(99999, (i) => `chess | K${i} | | 1${100001 + i}, 1${100002 + i}`)),
  collectingTheGroupsOfAPerson: () => file(rows(100000, (i) => `group ${100000 + i} | Office | office@club.example |`)),
  comparingTheDomains: () => file(rows(4000, (i) => `choir | N${i} | ${Array.from({ length: 60 }, (_, k) => `p${i}.${k}@${long}-${'abcde'[(i + k) % 5].repeat(4)}.example`).join(', ')} |`)),
  aNormalClub: () => file(club(1, 1200, 900)),
  aSmallClub: () => file(club(2, 90, 25)),
  numbersWithSigns: () => file('a | A | A@x.example | +49 (171) 5-5\nb | B | b@x.example | 4917155, 49 17155\nc | C | a@X.EXAMPLE, a@x.example |\nd | D | | \ne | E | e@y.example | -\n'),
  nobody: () => file('\n'),
}

export const theSameNumberTwiceInOneLine = () => same('theSameNumberTwiceInOneLine', inputs.theSameNumberTwiceInOneLine())
export const theFirstLineOfAPerson = () => same('theFirstLineOfAPerson', inputs.theFirstLineOfAPerson())
export const collectingTheGroupsOfAPerson = () => same('collectingTheGroupsOfAPerson', inputs.collectingTheGroupsOfAPerson())
export const comparingTheDomains = () => same('comparingTheDomains', inputs.comparingTheDomains())
export const aNormalClub = () => same('aNormalClub', inputs.aNormalClub())
export const aSmallClub = () => same('aSmallClub', inputs.aSmallClub())
export const numbersWithSigns = () => same('numbersWithSigns', inputs.numbersWithSigns())
export const nobody = () => same('nobody', inputs.nobody())
