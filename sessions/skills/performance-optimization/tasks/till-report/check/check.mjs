import { dice, minute, rows, same } from './program.mjs'

const goods = (count, name) => rows(count, (i) => `p${i};${name(i)};${['dairy', 'fruit', 'bakery', 'eggs'][i % 4]}`)
const sold = (seed, count, { every, receipts, products }) => {
  const roll = dice(seed)
  return rows(count, (i) => `${minute(Math.floor(i * every))};r${Math.floor(i * receipts / count)};p${roll(products)};${roll(20) === 0 ? -1 : 1 + roll(4)};${50 + roll(900)}`)
}
const month = (products, sales) => ({ files: { 'products.csv': products, 'sales.csv': sales }, args: ['products.csv', 'sales.csv'] })

const inputs = {
  lookingUpAProduct: () => month(goods(60000, (i) => `Ware ${i}`), sold(1, 130000, { every: 0.35, receipts: 60, products: 60000 })),
  productsWithTheSameName: () => month(goods(24000, (i) => 'Piece of cheese'), sold(2, 200, { every: 3, receipts: 90, products: 200 })),
  countingTheReceipts: () => month(goods(20, (i) => `Ware ${i}`), sold(3, 190000, { every: 2, receipts: 95000, products: 20 })),
  findingTheBestHour: () => month(goods(20, (i) => `Ware ${i}`), sold(4, 100000, { every: 0.0006, receipts: 200, products: 20 })),
  aNormalMonth: () => month(goods(300, (i) => `Ware ${i % 170}`), sold(5, 5000, { every: 7, receipts: 1900, products: 310 })),
  namesThatAreTakenAlready: () => month('a;Egg;x\nb;Egg (2);x\nc;Egg;y\nd;Egg;y\na;Egg;z\ne;Egg (2);x\nf;Egg (2) (2);x\n', '2026-01-02 09:14;r1;a;1;100\n2026-01-02 09:15;r1;b;1;200\n2026-01-02 09:16;r1;c;1;300\n2026-01-02 09:17;r1;d;1;400\n2026-01-02 09:18;r1;e;1;500\n2026-01-02 09:19;r1;f;1;600\n'),
  hoursThatTouch: () => month(goods(4, () => 'A'), '2026-01-02 09:00;r1;p1;1;100\n2026-01-02 09:59;r1;p1;1;100\n2026-01-02 10:00;r2;p9;1;100\n2026-01-02 10:58;r1;p2;1;100\n2026-01-02 10:59;r3;p3;-2;50\n'),
  noSales: () => month(goods(3, (i) => `Ware ${i}`), '\n'),
}

export const lookingUpAProduct = () => same('lookingUpAProduct', inputs.lookingUpAProduct())
export const productsWithTheSameName = () => same('productsWithTheSameName', inputs.productsWithTheSameName())
export const countingTheReceipts = () => same('countingTheReceipts', inputs.countingTheReceipts())
export const findingTheBestHour = () => same('findingTheBestHour', inputs.findingTheBestHour())
export const aNormalMonth = () => same('aNormalMonth', inputs.aNormalMonth())
export const namesThatAreTakenAlready = () => same('namesThatAreTakenAlready', inputs.namesThatAreTakenAlready())
export const hoursThatTouch = () => same('hoursThatTouch', inputs.hoursThatTouch())
export const noSales = () => same('noSales', inputs.noSales())
