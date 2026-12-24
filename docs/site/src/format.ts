import { languages, type LanguageId } from './languages.ts'

const tag = (language: LanguageId): string => languages.find((l) => l.id === language)?.tag ?? 'en'

export const int = (language: LanguageId, value: number): string =>
  new Intl.NumberFormat(tag(language), { maximumFractionDigits: 0 }).format(value)

export const decimal = (language: LanguageId, value: number, digits = 1): string =>
  new Intl.NumberFormat(tag(language), {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  }).format(value)

/** How to write a size given in KiB: in the largest unit that keeps the number at one or above. */
export function memoryOf(kib: number): { suffix: string; scale: number; digits: number } {
  if (kib >= 1024 ** 2) return { suffix: ' GiB', scale: 1 / 1024 ** 2, digits: 1 }
  return kib >= 1024
    ? { suffix: ' MiB', scale: 1 / 1024, digits: 0 }
    : { suffix: ' KiB', scale: 1, digits: 0 }
}

/** A signed percentage, such as -24.0% or +7.8%. */
export const percent = (language: LanguageId, value: number): string =>
  `${new Intl.NumberFormat(tag(language), { minimumFractionDigits: 1, maximumFractionDigits: 1, signDisplay: 'exceptZero' }).format(value)}%`

export const pValue = (language: LanguageId, p: number): string =>
  p < 0.001 ? `< ${decimal(language, 0.001, 3)}` : decimal(language, p, 3)

export function amount(language: LanguageId, metric: string, value: number): string {
  if (/cost|dollar/i.test(metric))
    return (
      (language === 'en' ? '$' : 'US$ ') +
      value.toLocaleString(tag(language), {
        maximumSignificantDigits: 3,
        minimumSignificantDigits: value >= 1 ? 3 : 1,
      })
    )
  if (/ms\b/i.test(metric))
    return value < 1000
      ? value.toLocaleString(tag(language), { maximumFractionDigits: 2 }) + ' ms'
      : decimal(language, value / 1000) + ' s'
  if (metric === 'points lost') return decimal(language, value, 3)
  if (metric.includes('KiB')) {
    const { suffix, scale, digits } = memoryOf(value)
    return decimal(language, value * scale, digits) + suffix
  }
  if (/turns|steps|calls/i.test(metric))
    return value.toLocaleString(tag(language), { maximumFractionDigits: 2 })
  return int(language, value)
}
