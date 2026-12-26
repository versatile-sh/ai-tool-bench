import { describe, expect, test } from 'bun:test'
import { existsSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import { casesPt } from './cases.pt.ts'
import { portugueseOf } from './portuguese.ts'

const [declared = '', words = ''] = Object.entries(casesPt)[0] ?? []

const numbersOf = (text: string): string => [...new Set(text.match(/\d+/g))].toSorted().join(' ')

describe('every sentence of a case', () => {
  test('has the same numbers in Portuguese', () => {
    const apart = Object.entries(casesPt).filter(([english, own]) => numbersOf(english) !== numbersOf(own))

    expect(apart).toEqual([])
  })
})

describe('portugueseOf', () => {
  describe('when a recording added what it left out after the declared sentence', () => {
    test('translates both', () => {
      const added = `${declared} Sessions left out on every side, because their group was interrupted: 6.`

      expect(portugueseOf(added)).toBe(
        `${words} Sessões deixadas de fora em todos os lados, porque o grupo foi interrompido: 6.`,
      )
    })
  })

  describe('when a recording says which times it left out', () => {
    test('translates each kind with its count', () => {
      const added = `${declared} The computer was busy at times: all times of 2 of 4 rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in 1 of 4 rounds, because the processors were at work right before. Everything else of these rounds counts.`

      expect(portugueseOf(added)).toBe(
        `${words} O computador esteve ocupado em alguns momentos: todos os tempos de 2 de 4 rodadas ficam de fora em todos os lados, porque uma sessão esperou um processador por mais de 2% do tempo; os tempos dos comandos ficam de fora em todos os lados em 1 de 4 rodadas, porque os processadores estavam trabalhando logo antes. Todo o resto dessas rodadas conta.`,
      )
    })
  })

  describe('when a recording says whose text was already in the cache', () => {
    test('translates the count and keeps the names of the sides', () => {
      const added = `${declared} 6 of 195 sessions found their whole text in the cache (original 2, esbuild 2, no-indent 2). They are counted at the price of storing it.`

      expect(portugueseOf(added)).toBe(
        `${words} 6 de 195 sessões acharam o texto inteiro no cache (original 2, esbuild 2, no-indent 2). Elas contam pelo preço de guardar o texto.`,
      )
    })
  })

  describe('when a side loaded the library of its job', () => {
    test('translates how many rounds are left out for it', () => {
      const added = `${declared} Rounds left out on every side, because a side loaded the library of its job from the internet: 9.`

      expect(portugueseOf(added)).toBe(
        `${words} Rodadas deixadas de fora em todos os lados, porque um dos lados baixou da internet a biblioteca da tarefa: 9.`,
      )
    })
  })

  describe('when readers decided about changes that the check does not know', () => {
    test('translates how many sessions of each side they decided', () => {
      const added = `${declared} In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: no-tool 3, codemod 12.`

      expect(portugueseOf(added)).toBe(
        `${words} Em algumas sessões o teste achou uma mudança que ele não conhece, e leitores que não viam o lado decidiram se ela está certa: no-tool 3, codemod 12.`,
      )
    })
  })

  describe('when readers read the changes that a check let pass', () => {
    test('translates how many passed and whose were called wrong', () => {
      const passed = `${declared} The checks let 205 changes pass, and readers who did not see the side called`

      expect(portugueseOf(`${passed} all of them right.`)).toBe(
        `${words} As checagens deixaram passar 205 mudanças, e leitores que não viam o lado disseram que todas estão certas.`,
      )
      expect(portugueseOf(`${passed} some of them wrong: no-tool 1, esbuild-command 3.`)).toBe(
        `${words} As checagens deixaram passar 205 mudanças, e leitores que não viam o lado disseram que algumas estão erradas: no-tool 1, esbuild-command 3.`,
      )
    })
  })

  describe('when the sentence is unknown', () => {
    test('has no Portuguese', () => {
      expect(portugueseOf('A sentence that no case file holds.')).toBeUndefined()
    })
  })
})

const repaired = (checks: string, verdicts: string) =>
  portugueseOf(
    `After the recording we repaired ${checks} hidden checks and judged the saved work again: ${verdicts} changed, and the side without indentation has 127 right answers in place of 129.`,
  )

describe('a text of which one sentence is new', () => {
  const known = 'Every question is about one place in a big file.'
  const other = 'In other languages, or in much smaller files, the numbers can be different.'

  test('is translated sentence by sentence, with the version at its end', () => {
    expect(portugueseOf(`${known} ${other} Version tested: esbuild 0.29.0.`)).toBe(
      'Toda pergunta é sobre um lugar num arquivo grande. Em outras linguagens, ou em arquivos bem menores, os números podem ser outros. Versão testada: esbuild 0.29.0.',
    )
  })

  test('stays without Portuguese while that sentence has none', () => {
    expect(portugueseOf(`${known} Nobody has translated this one.`)).toBeUndefined()
  })

  test('needs no new words when only its numbers changed', () => {
    expect(repaired('six', 'one verdict')).toBe(
      'Depois da gravação consertamos seis checagens escondidas e julgamos de novo o trabalho salvo: um veredito mudou, e o lado sem indentação tem 127 respostas certas em vez de 129.',
    )
    expect(repaired('two', 'three verdicts')).toContain('consertamos duas checagens escondidas')
    expect(repaired('two', 'three verdicts')).toContain('três vereditos mudaram')
  })
})

test('says in Portuguese what a recording leaves unjudged, and which sessions one rule alone makes wrong', () => {
  const added =
    'The words of this request can be understood as a question, so its sessions count for price, tokens and time, but not for right and wrong, on every side: fix-one import, 3 sessions. A change is right only when it still works with the version of Go or Node.js that the library promises in writing. Sessions that are wrong for this reason alone: rtk 1, caveman 2. One line of the table has the numbers without this rule.'
  const said = portugueseOf(`${declared} ${added}`)
  expect(said).toContain('em todos os lados: fix-one import, 3 sessões.')
  expect(said).toContain('Sessões que estão erradas só por isso: rtk 1, caveman 2.')
})

const ENGINE = join(dataRoot(), 'internal/session')

const formats = (file: string, pattern: RegExp): string[] =>
  [...readFileSync(join(ENGINE, file), 'utf8').matchAll(pattern)].map(([, format = '']) => format)

/** The sentences that the engine writes after the limits of a recording, with a count in each place. */
function addedByTheEngine(): string[] {
  const busy = formats('busy.go', /"((?:in every round|all times of|the times of commands)[^"]+)"/g)
  const added = formats('publish.go', /(?:Fprintf\(&out, |Sprintf\()" ([A-Z][^"]+)"/g)
  const cached = formats('price.go', /Sprintf\("(%d of %d sessions [^"]+)"/g)
  return [...added, ...cached]
    .flatMap((format) =>
      format.includes('busy at times') ? busy.map((one) => format.replace('%s', one)) : [format],
    )
    .map((format) => format.replaceAll('%d', '3').replaceAll('%s', 'rtk 1, caveman 2').replaceAll('%%', '%'))
}

describe.skipIf(!existsSync(join(ENGINE, 'publish.go')))('what the engine adds to a recording', () => {
  test('has its Portuguese before a result needs it', () => {
    const added = addedByTheEngine()
    expect(added.length).toBeGreaterThan(8)
    expect(added.filter((sentence) => !portugueseOf(`${declared} ${sentence}`))).toEqual([])
  })
})
