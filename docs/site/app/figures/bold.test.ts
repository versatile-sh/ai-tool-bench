import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { Bold } from './bold.tsx'

const drawn = (text: string): string => renderToStaticMarkup(createElement(Bold, null, text))

describe('a sentence with a number', () => {
  test('has the number in bold and leaves the full stop outside', () => {
    expect(drawn('Proven from 11.')).toBe('Proven from <b>11</b>.')
  })

  test('takes a count and its total as one number, in both languages', () => {
    expect(drawn('Better in 10 of 12 texts.')).toBe('Better in <b>10 of 12</b> texts.')
    expect(drawn('Melhor em 10 de 12 textos.')).toBe('Melhor em <b>10 de 12</b> textos.')
  })

  test('keeps the sign and the decimals', () => {
    expect(drawn('1.5% less, 7,5× as fast')).toBe('<b>1.5%</b> less, <b>7,5×</b> as fast')
  })

  test('keeps the unit of money and of time with its number', () => {
    expect(drawn('It costs $0.12, or US$ 0,12, in 9.1 s.')).toBe(
      'It costs <b>$0.12</b>, or <b>US$ 0,12</b>, in <b>9.1 s</b>.',
    )
  })

  test('stays as it is without one', () => {
    expect(drawn('No clear difference.')).toBe('No clear difference.')
  })
})
