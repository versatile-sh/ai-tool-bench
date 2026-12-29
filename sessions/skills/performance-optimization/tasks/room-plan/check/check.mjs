import { dice, minute, rows, same } from './program.mjs'

const file = (text) => ({ files: { 'bookings.csv': text }, args: ['bookings.csv'] })
const spread = (seed, count, rooms, minutes, long) => {
  const roll = dice(seed), needs = ['sink', 'hood', 'chairs', 'piano', 'screen', 'mats', 'Sink']
  return rows(count, () => {
    const from = roll(minutes)
    return `R${roll(rooms)};${minute(from)};${minute(from + 1 + roll(long))};Class ${roll(90)};${Array.from({ length: roll(4) }, () => needs[roll(7)]).join(', ')}`
  })
}

const inputs = {
  sortingIntoRooms: () => file(rows(60000, (i) => `R${i};${minute(9)};${minute(10)};x;`)),
  lookingForAnEarlierBooking: () => file(rows(180000, (i) => `Hall;${minute(i * 2)};${minute(i * 2 + 1)};c${i};`)),
  countingTheRoomsAtOneTime: () => file(rows(400, (i) => `C${i % 8};${minute(i)};${minute(5000000 + i * 3)};c${i};`)),
  countingTheNeeds: () => file(rows(60, (i) => `Hall;${minute(i)};${minute(i + 1)};c;${Array.from({ length: 2000 }, (_, k) => `thing ${i * 2000 + k}`).join(',')}`)),
  aNormalWeek: () => file(spread(1, 1500, 30, 9000, 120)),
  manyAtTheSameMinute: () => file(spread(2, 600, 12, 40, 30)),
  oneThatLastsForYears: () => file(`Hall;${minute(0)};${minute(500000)};x;\n` + spread(3, 300, 3, 4000, 90).replaceAll('R1;', 'Hall;')),
  oneAfterTheOther: () => file(rows(9, (i) => `B;${minute(i * 10)};${minute(i * 10 + 10)};c${i};a,b,a`) + rows(9, (i) => `A;${minute(i * 10 + 5)};${minute(i * 10 + 15)};c${i};`)),
  noBookings: () => file(''),
}

export const sortingIntoRooms = () => same('sortingIntoRooms', inputs.sortingIntoRooms())
export const lookingForAnEarlierBooking = () => same('lookingForAnEarlierBooking', inputs.lookingForAnEarlierBooking())
export const countingTheRoomsAtOneTime = () => same('countingTheRoomsAtOneTime', inputs.countingTheRoomsAtOneTime())
export const countingTheNeeds = () => same('countingTheNeeds', inputs.countingTheNeeds())
export const aNormalWeek = () => same('aNormalWeek', inputs.aNormalWeek())
export const manyAtTheSameMinute = () => same('manyAtTheSameMinute', inputs.manyAtTheSameMinute())
export const oneThatLastsForYears = () => same('oneThatLastsForYears', inputs.oneThatLastsForYears())
export const oneAfterTheOther = () => same('oneAfterTheOther', inputs.oneAfterTheOther())
export const noBookings = () => same('noBookings', inputs.noBookings())
