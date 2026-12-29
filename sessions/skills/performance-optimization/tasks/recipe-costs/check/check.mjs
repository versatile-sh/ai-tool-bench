import { day, dice, rows, same } from './program.mjs'

const files = (recipes, prices, on = '2026-03-01') => ({ files: { 'recipes.txt': recipes, 'prices.txt': prices }, args: ['recipes.txt', 'prices.txt', on] })
const company = (seed, count, products) => {
  const roll = dice(seed)
  const recipes = rows(count, (i) => `${roll(3) ? '' : '* '}Dish ${i} = ${Array.from({ length: 1 + roll(4) }, () => `${1 + roll(9)} ${i > 2 && roll(3) === 0 ? `Dish ${Math.max(0, i - 1 - roll(6))}` : `Raw ${roll(products)}`}`).join(' + ')}`)
  return [recipes, rows(products * 3, () => `Raw ${roll(products)} ${day(roll(90) - 10)} ${roll(400)}`)]
}
const levels = (count, menu) => `${menu}Sauce 0 = 1 Salt + 1 Water\nJus 0 = 2 Salt + 1 Wine\n` + rows(count, (i) => `Sauce ${i + 1} = 1 Sauce ${i} + 1 Jus ${i}\nJus ${i + 1} = 1 Jus ${i} + 2 Sauce ${i}`)

const inputs = {
  thePriceOfARawProduct: () => files('* Bread = 2 Flour\n', rows(90000, (i) => `Flour ${day(Math.floor(i / 40) - 2300)} ${i % 90}`)),
  recipesThatAreUsedOnManyWays: () => files(levels(40, '') + '* Soup = 1 Sauce 40\n', 'Salt 2026-01-01 1\nWine 2026-01-01 9\n'),
  rawProductsThatWereFoundBefore: () => files(`* Mix = ${Array.from({ length: 100000 }, (_, i) => `1 Raw ${i}`).join(' + ')}\n`, rows(100000, (i) => `Raw ${i} 2026-01-01 1`)),
  theWidthOfTheColumns: () => files(rows(45000, (i) => `* Dish ${i} = ${1 + i % 900} Salt`), 'Salt 2026-01-01 7\n'),
  aNormalKitchen: () => files(...company(1, 400, 60)),
  aSmallKitchen: () => files(...company(2, 25, 9)),
  aPriceThatComesLater: () => files('* A = 1 X + 1 Y + 1 Z\nB = 1 W\n', 'X 2026-03-02 5\nY 2026-03-01 6\nY 2026-03-01 7\nY 2026-02-01 8\nW 2026-04-01 1\nZ 2026-04-01 1\nZ 2026-01-01 2\n'),
  noDishes: () => files('Dough = 1 Flour\n', ''),
}

export const thePriceOfARawProduct = () => same('thePriceOfARawProduct', inputs.thePriceOfARawProduct())
export const recipesThatAreUsedOnManyWays = () => same('recipesThatAreUsedOnManyWays', inputs.recipesThatAreUsedOnManyWays())
export const rawProductsThatWereFoundBefore = () => same('rawProductsThatWereFoundBefore', inputs.rawProductsThatWereFoundBefore())
export const theWidthOfTheColumns = () => same('theWidthOfTheColumns', inputs.theWidthOfTheColumns())
export const aNormalKitchen = () => same('aNormalKitchen', inputs.aNormalKitchen())
export const aSmallKitchen = () => same('aSmallKitchen', inputs.aSmallKitchen())
export const aPriceThatComesLater = () => same('aPriceThatComesLater', inputs.aPriceThatComesLater())
export const noDishes = () => same('noDishes', inputs.noDishes())
