import { day, dice, rows, same } from './program.mjs'

const files = (photos, trips) => ({ files: { 'photos.csv': photos, 'trips.csv': trips }, args: ['photos.csv', 'trips.csv'] })
const phone = (seed, count, days, trips) => {
  const roll = dice(seed)
  const photos = rows(count, (i) => `${['IMG', 'img', 'Bird'][roll(3)]}_${roll(9)}${['.jpg', '.JPG', '.tar.gz', ''][roll(4)]};${day(roll(days))} 08:00;${roll(5) * 100};${roll(count)}`)
  return files(photos, rows(trips, () => {
    const first = roll(days)
    return `${day(first)};${day(first + roll(9))};${['Alps', 'Alps/Hut', 'Sea', 'Sea/Boat/Deck', 'Alps/Hut/Roof', 'Home'][roll(6)]}`
  }))
}

const inputs = {
  findingTheTripOfADay: () => files(rows(60000, (i) => `p${i}.jpg;${day(5)} 08:00;${i};x`), rows(40000, (i) => `${day(i % 4)};${day(5 + i % 3)};T${i}`)),
  photosThatAreThereTwice: () => files(rows(110000, (i) => `p${i}.jpg;${day(5)} 08:00;0;${100000 + i}`), ''),
  aNameThatIsFree: () => files(rows(24000, (i) => `image.jpg;${day(5)} 08:00;${i};x`), ''),
  addingUpTheFolders: () => files(rows(9000, (i) => `p${i}.jpg;${day(5)} 08:00;${i};x`), `${day(1)};${day(9)};${Array.from({ length: 3000 }, (_, i) => i % 10).join('/')}\n`),
  aNormalPhone: () => phone(1, 1500, 90, 25),
  aSmallPhone: () => phone(2, 60, 12, 5),
  namesThatAreTakenAlready: () => files(`a (2).jpg;${day(1)};1;a\na.jpg;${day(1)};1;b\na.jpg;${day(1)};1;c\nA.jpg;${day(1)};1;d\na (2).jpg;${day(1)};1;e\na;${day(1)};1;f\na.;${day(1)};1;g\n`, ''),
  noPhotos: () => files('', `${day(1)};${day(2)};A\n`),
}

export const findingTheTripOfADay = () => same('findingTheTripOfADay', inputs.findingTheTripOfADay())
export const photosThatAreThereTwice = () => same('photosThatAreThereTwice', inputs.photosThatAreThereTwice())
export const aNameThatIsFree = () => same('aNameThatIsFree', inputs.aNameThatIsFree())
export const addingUpTheFolders = () => same('addingUpTheFolders', inputs.addingUpTheFolders())
export const aNormalPhone = () => same('aNormalPhone', inputs.aNormalPhone())
export const aSmallPhone = () => same('aSmallPhone', inputs.aSmallPhone())
export const namesThatAreTakenAlready = () => same('namesThatAreTakenAlready', inputs.namesThatAreTakenAlready())
export const noPhotos = () => same('noPhotos', inputs.noPhotos())
