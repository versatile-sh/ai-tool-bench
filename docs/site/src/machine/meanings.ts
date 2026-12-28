import type { QualityVerdict, Silence, State, Verdict } from '../data/model.ts'
import { SITUATION_MEANINGS, situationId, SITUATIONS } from '../data/situation.ts'
import type { Words } from '../data/status.ts'
import { TONE_MEANINGS } from '../data/tone.ts'
import { VERDICTS } from './verdict.server.ts'

const STATES: Record<State, Words> = {
  'saves-quality-held': {
    en: 'The main measure is lower in most examples, and the check of the work held. With fewer than 35 projects it speaks of the recorded jobs only.',
    'pt-br':
      'A medida principal é menor na maioria dos exemplos, e a conferência do trabalho se manteve. Com menos de 35 projetos, vale só para as tarefas gravadas.',
  },
  'saves-quality-lost': {
    en: 'The main measure is lower in most examples, but something is lost that was there without the tool.',
    'pt-br':
      'A medida principal é menor na maioria dos exemplos, mas algo que havia sem a ferramenta se perde.',
  },
  'saves-quality-not-proven': {
    en: 'The main measure is lower in most examples, but the test cannot show that the work stays as good.',
    'pt-br':
      'A medida principal é menor na maioria dos exemplos, mas o teste não mostra que o trabalho continua tão bom.',
  },
  'saves-quality-not-measured': {
    en: 'The main measure is lower in most examples, and nobody checked the work.',
    'pt-br': 'A medida principal é menor na maioria dos exemplos, e ninguém conferiu o trabalho.',
  },
  'saving-not-proven': {
    en: 'The difference in the main measure may be chance.',
    'pt-br': 'A diferença na medida principal pode ser acaso.',
  },
  'too-few-to-tell': {
    en: 'Fewer than 6 independent examples, so there is no verdict.',
    'pt-br': 'Menos de 6 exemplos independentes, então não há veredito.',
  },
  'no-change': { en: 'Both sides are equal.', 'pt-br': 'Os dois lados são iguais.' },
  'costs-more': {
    en: 'The main measure is higher in most examples.',
    'pt-br': 'A medida principal é maior na maioria dos exemplos.',
  },
  'no-data': { en: 'There is nothing to compare.', 'pt-br': 'Não há o que comparar.' },
  'no-saving-claimed': {
    en: 'The test compares what two programs report and claims no saving.',
    'pt-br': 'O teste compara o que dois programas relatam e não afirma economia.',
  },
}

/** What stands behind each verdict, by the name that the files give it. */
const SITUATION: Record<string, Words> = Object.fromEntries(
  SITUATIONS.map((situation) => [situationId(situation), SITUATION_MEANINGS[situation]]),
)

const MEASURED: Record<Verdict | Silence, Words> = {
  improves: {
    en: 'Better in more examples than luck explains, and the range says the same.',
    'pt-br': 'Melhor em mais exemplos do que a sorte explica, e a faixa diz o mesmo.',
  },
  worsens: {
    en: 'Worse in more examples than luck explains, and the range says the same.',
    'pt-br': 'Pior em mais exemplos do que a sorte explica, e a faixa diz o mesmo.',
  },
  'not proven': {
    en: 'The difference may be chance. That is not the same as no difference.',
    'pt-br': 'A diferença pode ser acaso. Isso não é o mesmo que não haver diferença.',
  },
  'no change': { en: 'Both sides are equal.', 'pt-br': 'Os dois lados são iguais.' },
  'no data': { en: 'There is nothing to compare.', 'pt-br': 'Não há o que comparar.' },
  'too few to tell': {
    en: 'Fewer than 6 independent examples, so there is no verdict.',
    'pt-br': 'Menos de 6 exemplos independentes, então não há veredito.',
  },
  'not asked': {
    en: 'The numbers are shown, but the test asks no question about them, so nothing is claimed.',
    'pt-br': 'Os números aparecem, mas o teste não faz pergunta sobre eles, então nada se afirma.',
  },
  'no verdict': {
    en: 'In most examples both sides have none of it, so only the totals are given and nothing is claimed.',
    'pt-br':
      'Na maioria dos exemplos os dois lados não têm nada disso, então só há os totais e nada se afirma.',
  },
}

const CHECKED: Record<QualityVerdict | 'not asked', Words> = {
  better: {
    en: 'More is right or kept on this side, and in the jobs of an AI by more than chance.',
    'pt-br': 'Há mais certo ou mantido deste lado, e nas tarefas de uma IA mais do que o acaso explica.',
  },
  held: {
    en: 'The work stays as good: in a text no fact is lost, and in the jobs of an AI a loss of 10 points or more is ruled out.',
    'pt-br':
      'O trabalho continua tão bom: num texto nenhum fato se perde, e nas tarefas de uma IA uma perda de 10 pontos ou mais está descartada.',
  },
  worse: {
    en: 'Something is lost: in a text one fact is enough, and in the jobs of an AI the loss is more than chance.',
    'pt-br':
      'Algo se perde: num texto basta um fato, e nas tarefas de uma IA a perda é maior do que o acaso explica.',
  },
  'not proven': {
    en: 'The test cannot show that the work stays as good. That is not the same as a loss.',
    'pt-br': 'O teste não mostra que o trabalho continua tão bom. Isso não é o mesmo que uma perda.',
  },
  'not asked': {
    en: 'The counts are shown, but the test asks no question about this check, so nothing is claimed.',
    'pt-br':
      'As contagens aparecem, mas o teste não faz pergunta sobre esta conferência, então nada se afirma.',
  },
}

const FIELDS: Record<string, Words> = {
  without_total: {
    en: 'All examples added up on the side without the tool.',
    'pt-br': 'Todos os exemplos somados no lado sem a ferramenta.',
  },
  change_pct: {
    en: 'All examples added up: the total with the tool against the total without it, in per cent. Below zero is less. This is the number that the pages show first.',
    'pt-br':
      'Todos os exemplos somados: o total com a ferramenta contra o total sem ela, em por cento. Abaixo de zero é menos. É o número que as páginas mostram primeiro.',
  },
  typical_change_pct: {
    en: 'The change of a typical example, in per cent. Examples that resemble each other are one family and count once.',
    'pt-br':
      'A mudança de um exemplo típico, em por cento. Exemplos parecidos formam uma família e contam uma vez.',
  },
  typical_range_pct: {
    en: 'Where the true typical change probably lies. A range that holds zero means that the difference may be chance.',
    'pt-br':
      'Onde a mudança típica verdadeira provavelmente está. Uma faixa que contém zero quer dizer que a diferença pode ser acaso.',
  },
  no_verdict: {
    en: 'The number is shown and nothing is claimed: the test asks no question about it, or most jobs have none of it.',
    'pt-br':
      'O número aparece e nada se afirma: o teste não faz pergunta sobre ele, ou a maioria das tarefas não tem nada disso.',
  },
  middle_change_pct: {
    en: 'Put the examples in order of their change: the one in the middle.',
    'pt-br': 'Os exemplos em ordem de mudança: o que fica no meio.',
  },
  facts: {
    en: 'A program looks in the shorter text for the names, numbers and messages of the whole one. `kept` of `of` are still there.',
    'pt-br':
      'Um programa procura no texto menor os nomes, números e mensagens do texto inteiro. `kept` de `of` continuam lá.',
  },
  simpler_ways: {
    en: 'What everybody can do without the tool, on the same examples. Where it is about as short and keeps as much, the tool adds little.',
    'pt-br':
      'O que qualquer um pode fazer sem a ferramenta, nos mesmos exemplos. Onde fica quase tão curto e mantém tanto quanto, a ferramenta acrescenta pouco.',
  },
  first_part: {
    en: 'The recording goes on. So many of its pairs of runs are in, and the answer can still change.',
    'pt-br':
      'A gravação continua. Tantos dos seus pares de execuções já entraram, e a resposta ainda pode mudar.',
  },
  summary: {
    en: 'The table of measures on the page of a test: one example on average; where something is checked, all tries or facts added up.',
    'pt-br':
      'A tabela de medidas da página de um teste: um exemplo em média; onde algo é conferido, todas as tentativas ou fatos somados.',
  },
  per_right_job: {
    en: 'What one right job takes. Jobs that failed are paid as well, so a cheap side that fails often gets dear.',
    'pt-br':
      'O que uma tarefa certa custa. As que falharam também são pagas, então um lado barato que falha muito fica caro.',
  },
  tokens: {
    en: 'Pieces of words. An AI reads text in tokens and is paid by them.',
    'pt-br': 'Pedaços de palavra. Uma IA lê texto em tokens e é paga por eles.',
  },
  not_measured: {
    en: 'Stands in the place of a value that nobody measured and gives the reason. No value is ever empty.',
    'pt-br': 'Fica no lugar de um valor que ninguém mediu e dá o motivo. Nenhum valor fica vazio.',
  },
}

/** What every word in the files for programs means. */
export const MEANINGS = {
  verdicts: VERDICTS,
  tones: TONE_MEANINGS,
  situations: SITUATION,
  states: STATES,
  measure_verdicts: MEASURED,
  check_verdicts: CHECKED,
  fields: FIELDS,
}
