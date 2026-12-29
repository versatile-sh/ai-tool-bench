import { dice, minute, rows, same, two } from './program.mjs'

const file = (text) => ({ files: { 'readings.csv': text }, args: ['readings.csv'] })
const river = (seed, count, buoys, every) => {
  const roll = dice(seed), zones = ['', '', ';Europe/Berlin', ';Asia/Tokyo', ';America/St_Johns', ';']
  return rows(count, (i) => {
    const buoy = roll(buoys)
    return `${minute(Math.floor(i * every))};b${buoy};${roll(300) - 60}${zones[buoy % 6]}`
  })
}

const inputs = {
  findingTheBuoyOfALine: () => file(rows(120000, (i) => `${minute(9)};b${i % 60000};${i % 90}`)),
  theDayInAnotherZone: () => file(rows(130000, (i) => `${minute(Math.floor(i / 300))};b${i % 300};${i % 90};${['Asia/Tokyo', 'Europe/Berlin', 'America/Lima'][i % 3]}`)),
  theAverageOverTheTime: () => file(rows(700, (i) => `2005-01-01 00:${two(i % 60)};b${i};${i}`) + rows(700, (i) => `2026-01-01 00:00;b${i};${i}`)),
  countingTheRecords: () => file(rows(90000, (i) => `${minute(i)};b;${i % 300}`)),
  aNormalMonth: () => file(river(1, 4000, 40, 11)),
  aFewBuoys: () => file(river(2, 200, 5, 7)),
  belowZero: () => file(`${minute(0)};a;-3\n${minute(1)};a;-4\n${minute(3)};a;-3\n${minute(3)};a;9\n${minute(5)};c;1\n${minute(5)};c;-7\n${minute(5)};B;-7;\n`),
  noReadings: () => file('\n'),
}

export const findingTheBuoyOfALine = () => same('findingTheBuoyOfALine', inputs.findingTheBuoyOfALine())
export const theDayInAnotherZone = () => same('theDayInAnotherZone', inputs.theDayInAnotherZone())
export const theAverageOverTheTime = () => same('theAverageOverTheTime', inputs.theAverageOverTheTime())
export const countingTheRecords = () => same('countingTheRecords', inputs.countingTheRecords())
export const aNormalMonth = () => same('aNormalMonth', inputs.aNormalMonth())
export const aFewBuoys = () => same('aFewBuoys', inputs.aFewBuoys())
export const belowZero = () => same('belowZero', inputs.belowZero())
export const noReadings = () => same('noReadings', inputs.noReadings())
