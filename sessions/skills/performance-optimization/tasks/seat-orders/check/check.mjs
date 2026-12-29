import { dice, rows, same } from './program.mjs'

const files = (hall, orders) => ({ files: { 'hall.txt': hall, 'orders.txt': orders }, args: ['hall.txt', 'orders.txt'] })
const concert = (seed, count, people, seats, orders, most) => {
  const roll = dice(seed)
  return files(rows(count, (i) => `R${i} ${1 + roll(seats)}`), rows(orders, () => `P ${Math.min(roll(people), roll(people))};${1 + Math.min(roll(most), roll(most))}`))
}

const inputs = {
  findingARow: () => files(rows(100000, (i) => `R${i} 2`), rows(85000, (i) => `P${i % 40};3`)),
  findingAPerson: () => files('A 10\nB 90\n', rows(120000, (i) => `P${i % 110000};91`)),
  writingDownTheSeatsOfAPerson: () => files('A 9\n' + rows(200, (i) => `R${i} 500`), rows(50000, (i) => (i % 2 ? 'Other;1' : 'Travel company;1'))),
  drawingARow: () => files('A 400000\n', rows(40, () => 'Everybody;9999')),
  aNormalConcert: () => concert(1, 60, 300, 30, 420, 6),
  aSmallHall: () => concert(2, 5, 12, 9, 25, 4),
  theLastSeats: () => files('A 3\nB 1\nC 3\n', 'x;4\ny;2\ny;2\nx;1\nz;1\ny;1\nz;9\n'),
  nobodyOrders: () => files('A 3\n', ''),
}

export const findingARow = () => same('findingARow', inputs.findingARow())
export const findingAPerson = () => same('findingAPerson', inputs.findingAPerson())
export const writingDownTheSeatsOfAPerson = () => same('writingDownTheSeatsOfAPerson', inputs.writingDownTheSeatsOfAPerson())
export const drawingARow = () => same('drawingARow', inputs.drawingARow())
export const aNormalConcert = () => same('aNormalConcert', inputs.aNormalConcert())
export const aSmallHall = () => same('aSmallHall', inputs.aSmallHall())
export const theLastSeats = () => same('theLastSeats', inputs.theLastSeats())
export const nobodyOrders = () => same('nobodyOrders', inputs.nobodyOrders())
