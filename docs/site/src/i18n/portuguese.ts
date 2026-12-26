import { firstPartOf, firstPartWords } from '../data/first-part.ts'
import { casesPt } from './cases.pt.ts'
import { functionPt } from './functions.pt.ts'
import { sentencesPt } from './sentences.pt.ts'

const BUSY = 'O computador esteve ocupado em alguns momentos:'
const REST = 'Todo o resto dessas rodadas conta.'
const waited = (lost?: string, of?: string): string =>
  `todos os tempos de ${lost} de ${of} rodadas ficam de fora em todos os lados, porque uma sessão esperou um processador por mais de 2% do tempo`
const besideWork = (lost?: string, of?: string): string =>
  `os tempos dos comandos ficam de fora em todos os lados em ${lost} de ${of} rodadas, porque os processadores estavam trabalhando logo antes`

/** What a recording adds after the limits that were declared, with the counts it found. */
const ADDED: [RegExp, (...found: string[]) => string][] = [
  [
    / The computer was busy in every round, so no time is published\./,
    () => 'O computador estava ocupado em todas as rodadas, então nenhum tempo é publicado.',
  ],
  [
    / The times of (\d+) of (\d+) rounds are left out on every side, because the computer was busy; everything else of these rounds counts\./,
    (busy, rounds) =>
      `Os tempos de ${busy} de ${rounds} rodadas ficam de fora em todos os lados, porque o computador estava ocupado; todo o resto dessas rodadas conta.`,
  ],
  [
    / The computer was busy at times: in every round a session waited for a processor for more than 2% of its time, so no time is published\. Everything else of these rounds counts\./,
    () =>
      `${BUSY} em todas as rodadas uma sessão esperou um processador por mais de 2% do tempo, então nenhum tempo é publicado. ${REST}`,
  ],
  [
    / The computer was busy at times: all times of (\d+) of (\d+) rounds are left out on every side, because a session waited for a processor for more than 2% of its time; the times of commands are left out on every side in (\d+) of (\d+) rounds, because the processors were at work right before\. Everything else of these rounds counts\./,
    (all, of, commands, rounds) => `${BUSY} ${waited(all, of)}; ${besideWork(commands, rounds)}. ${REST}`,
  ],
  [
    / The computer was busy at times: all times of (\d+) of (\d+) rounds are left out on every side, because a session waited for a processor for more than 2% of its time\. Everything else of these rounds counts\./,
    (all, of) => `${BUSY} ${waited(all, of)}. ${REST}`,
  ],
  [
    / The computer was busy at times: the times of commands are left out on every side in (\d+) of (\d+) rounds, because the processors were at work right before\. Everything else of these rounds counts\./,
    (commands, rounds) => `${BUSY} ${besideWork(commands, rounds)}. ${REST}`,
  ],
  [
    / In some sessions the hidden check did not finish, so nobody knows whether the job was right: ([^.]+)\./,
    (found) =>
      `Em algumas sessões o teste oculto não terminou, então ninguém sabe se a tarefa saiu certa: ${found}.`,
  ],
  [
    / Some sessions ended in an error or ran out of time and count as not right: ([^.]+)\./,
    (found) => `Algumas sessões terminaram em erro ou estouraram o tempo e contam como erradas: ${found}.`,
  ],
  [
    / Sessions left out on every side, because their group was interrupted: (\d+)\./,
    (found) => `Sessões deixadas de fora em todos os lados, porque o grupo foi interrompido: ${found}.`,
  ],
  [
    / (\d+) of (\d+) sessions found their whole text in the cache \(([^)]+)\)\. They are counted at the price of storing it\./,
    (found, of, sides) =>
      `${found} de ${of} sessões acharam o texto inteiro no cache (${sides}). Elas contam pelo preço de guardar o texto.`,
  ],
  [
    / Rounds left out on every side, because a side loaded the library of its job from the internet: (\d+)\./,
    (found) =>
      `Rodadas deixadas de fora em todos os lados, porque um dos lados baixou da internet a biblioteca da tarefa: ${found}.`,
  ],
  [/ No round is left of: ([^.]+)\./, (found) => `Não sobrou nenhuma rodada de: ${found}.`],
  [
    / In some sessions the check found a change that it does not know, and readers who did not see the side decided whether it is right: ([^.]+)\./,
    (found) =>
      `Em algumas sessões o teste achou uma mudança que ele não conhece, e leitores que não viam o lado decidiram se ela está certa: ${found}.`,
  ],
  [
    / The checks let (\d+) changes pass, and readers who did not see the side called all of them right\./,
    (passed) =>
      `As checagens deixaram passar ${passed} mudanças, e leitores que não viam o lado disseram que todas estão certas.`,
  ],
  [
    / The checks let (\d+) changes pass, and readers who did not see the side called some of them wrong: ([^.]+)\./,
    (passed, wrong) =>
      `As checagens deixaram passar ${passed} mudanças, e leitores que não viam o lado disseram que algumas estão erradas: ${wrong}.`,
  ],
  [
    / Rounds recorded again on every side, because the program that leads the sessions to the model had ended: (\d+), with (\d+) sessions\./,
    (rounds, sessions) =>
      `Rodadas gravadas de novo em todos os lados, porque o programa que leva as sessões até o modelo tinha parado: ${rounds}, com ${sessions} sessões.`,
  ],
  [
    / Installing a side failed at first and began again from a clean state: ([\w-]+) before (\d+) sessions, with at most (\d+) tries\./,
    (side, sessions, tries) =>
      `A instalação de um lado falhou no começo e recomeçou do zero: ${side} antes de ${sessions} ${sessions === '1' ? 'sessão' : 'sessões'}, com no máximo ${tries} tentativas.`,
  ],
  [
    / A change is right only when it still works with the version of Go or Node\.js that the library promises in writing\. No session is wrong for this reason alone, so all numbers are the same without it\./,
    () =>
      'Uma mudança só está certa quando ainda funciona com a versão do Go ou do Node.js que a biblioteca promete por escrito. Nenhuma sessão está errada só por isso, então todos os números são iguais sem essa regra.',
  ],
  [
    / The words of this request can be understood as a question, so its sessions count for price, tokens and time, but not for right and wrong, on every side: ([\w-]+ [\w-]+), (\d+) sessions?\./,
    (request, sessions) =>
      `As palavras deste pedido podem ser entendidas como uma pergunta, então as sessões dele contam para preço, tokens e tempo, mas não como certas nem como erradas, em todos os lados: ${request}, ${sessions} ${sessions === '1' ? 'sessão' : 'sessões'}.`,
  ],
  [
    / A change is right only when it still works with the version of Go or Node\.js that the library promises in writing\. Sessions that are wrong for this reason alone: ([^.]+)\. One line of the table has the numbers without this rule\./,
    (wrong) =>
      `Uma mudança só está certa quando ainda funciona com a versão do Go ou do Node.js que a biblioteca promete por escrito. Sessões que estão erradas só por isso: ${wrong}. Uma linha da tabela tem os números sem essa regra.`,
  ],
]

/** The numbers up to thirteen as words, before a masculine and before a feminine noun. */
const NUMBERS: Record<string, [string, string]> = {
  one: ['um', 'uma'],
  two: ['dois', 'duas'],
  three: ['três', 'três'],
  four: ['quatro', 'quatro'],
  five: ['cinco', 'cinco'],
  six: ['seis', 'seis'],
  seven: ['sete', 'sete'],
  eight: ['oito', 'oito'],
  nine: ['nove', 'nove'],
  ten: ['dez', 'dez'],
  eleven: ['onze', 'onze'],
  twelve: ['doze', 'doze'],
  thirteen: ['treze', 'treze'],
}

const numberPt = (word = '', gender: 0 | 1 = 0): string => NUMBERS[word.toLowerCase()]?.[gender] ?? word

/** What is written by hand after a recording, with its numbers left open. */
const COUNTED: [RegExp, (...found: string[]) => string][] = [
  [
    /^After the (recording|first part) we repaired (\w+) hidden checks and judged the saved work again: (\w+) verdicts? changed, and the side without indentation has (\d+) right answers in place of (\d+)( in that part)?\.$/,
    (when, checks, verdicts = '', right, before, part) =>
      `Depois da ${when === 'recording' ? 'gravação' : 'primeira parte'} consertamos ${numberPt(checks, 1)} checagens escondidas e julgamos de novo o trabalho salvo: ${numberPt(verdicts)} ${/^(one|1)$/.test(verdicts) ? 'veredito mudou' : 'vereditos mudaram'}, e o lado sem indentação tem ${right} respostas certas em vez de ${before}${part ? ' nessa parte' : ''}.`,
  ],
  [
    /^After the (recording|first part) we repaired (\w+) hidden checks and judged the saved work again: no verdict changed\.$/,
    (when, checks) =>
      `Depois da ${when === 'recording' ? 'gravação' : 'primeira parte'} consertamos ${numberPt(checks, 1)} checagens escondidas e julgamos de novo o trabalho salvo: nenhum veredito mudou.`,
  ],
  [
    /^The repaired checks still let (\d+) of (\d+) wrong changes from outside pass\.$/,
    (passed, of) =>
      `As checagens consertadas ainda deixam passar ${passed} de ${of} mudanças erradas que vieram de fora.`,
  ],
  [
    /^(\w+) more jobs were recorded and count nowhere, because the value that we had changed in them contradicts a public one; ([\w-]+) is the first recording with them\.$/,
    (jobs, id) =>
      `Outras ${numberPt(jobs, 1)} tarefas foram gravadas e não contam em lugar nenhum, porque o valor que mudamos nelas contradiz um valor público; ${id} é a primeira gravação, com elas.`,
  ],
]

const countedPt = (english: string): string | undefined => {
  for (const [sentence, say] of COUNTED) {
    const found = sentence.exec(english)
    if (found) return say(...found.slice(1))
  }
  return undefined
}

/** A text that is not known as a whole, when each of its sentences is. */
function bySentence(english: string): string | undefined {
  const said = english.split(/(?<=[.!?]) /).map((one) => sentencesPt[one] ?? casesPt[one] ?? countedPt(one))
  return said.every((one) => one !== undefined) ? said.join(' ') : undefined
}

const RUNS = /^(\d+)(?: to (\d+))? per job and side, (\d+) sessions$/

const VERSION = /^Version tested: ([^,;]+ \d+(?:\.\d+)+)\.$/

/** A skill has no number of a version, so its commit stands in the place of one. */
const COMMIT = /^Version tested: the file of commit ([0-9a-f]{7,40})\.$/

/** A sentence as the case file has it: whole, or with the tested version at its end. */
function declaredOf(english: string): string | undefined {
  if (english in casesPt) return casesPt[english]
  const [, from, to, sessions] = RUNS.exec(english) ?? []
  if (sessions) return `${to ? `de ${from} a ${to}` : from} por tarefa e lado, ${sessions} sessões`
  const [head = '', tail = ''] = english.split(/ (?=Version tested: )/)
  const tested = VERSION.exec(tail)?.[1]
  const commit = COMMIT.exec(tail)?.[1]
  const version =
    casesPt[tail] ??
    (tested && `Versão testada: ${tested}.`) ??
    (commit && `Versão testada: o arquivo do commit ${commit}.`)
  const said = casesPt[head] ?? bySentence(head)
  if (!tail) return said
  return said && version ? `${said} ${version}` : undefined
}

function withAdded(english: string): string | undefined {
  let declared = english
  const added: string[] = []
  for (const [sentence, say] of ADDED)
    declared = declared.replace(sentence, (...found: string[]) => {
      added.push(say(...found.slice(1)))
      return ''
    })
  const first = declaredOf(declared)
  return added.length > 0 && first ? [first, ...added].join(' ') : undefined
}

/** The Portuguese of a sentence from a case. The sentences about the version tested and about the sessions left out are translated on their own. */
export function portugueseOf(english: string): string | undefined {
  const part = firstPartOf(english)
  if (part) return firstPartWords('pt-br', part)
  return declaredOf(english) ?? withAdded(english) ?? functionPt(english)
}
