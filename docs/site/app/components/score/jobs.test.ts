import { describe, expect, test } from 'bun:test'
import { changeSaid } from './jobs.tsx'

describe('changeSaid', () => {
  test('takes the singular for a count of one', () => {
    expect([
      changeSaid('pt-br', 'right', '-1'),
      changeSaid('pt-br', 'right', '+1'),
      changeSaid('pt-br', 'requests', '-1'),
      changeSaid('en', 'requests', '+1'),
      changeSaid('pt-br', 'right', '-1', true),
      changeSaid('en', 'right', '-1', true),
    ]).toEqual([
      '1 certa a menos',
      '1 certa a mais',
      '1 pedido a menos',
      '1 more request',
      '1 fato a menos',
      '1 fewer fact',
    ])
  })

  test('takes the singular in Portuguese for every count under two, and in English for one alone', () => {
    expect([changeSaid('pt-br', 'requests', '+1,4'), changeSaid('en', 'requests', '+1.4')]).toEqual([
      '1,4 pedido a mais',
      '1.4 more requests',
    ])
  })

  test('keeps the plural from two on', () => {
    expect([changeSaid('pt-br', 'right', '-3'), changeSaid('en', 'requests', '-2')]).toEqual([
      '3 certas a menos',
      '2 fewer requests',
    ])
  })
})
