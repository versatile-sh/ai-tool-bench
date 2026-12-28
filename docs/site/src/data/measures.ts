import type { Words } from './status.ts'

export type Unit = 'usd' | 'ms' | 'tokens' | 'lines' | 'bytes' | 'kib' | 'count' | 'share'

/** The plain name of a measure, one sentence about it and the unit its values are in. */
export type MeasureWords = { name: Words; about: Words; unit: Unit }

const words = (en: [string, string], pt: [string, string], unit: Unit): MeasureWords => ({
  name: { en: en[0], 'pt-br': pt[0] },
  about: { en: en[1], 'pt-br': pt[1] },
  unit,
})

export const BETTER: Record<'lower' | 'higher', Words> = {
  lower: { en: 'Lower is better.', 'pt-br': 'Quanto menor, melhor.' },
  higher: { en: 'Higher is better.', 'pt-br': 'Quanto maior, melhor.' },
}

const COST = words(
  ['Cost', 'What the calls to the model cost at list price.'],
  ['Custo', 'Quanto as chamadas ao modelo custaram pelo preço de tabela.'],
  'usd',
)

const WARM_COST = words(
  [
    'Cost right after another session',
    'What a session costs when another one of the last hour began the same way, at list price.',
  ],
  [
    'Custo logo depois de outra sessão',
    'Quanto uma sessão custa quando outra da última hora começou igual, pelo preço de tabela.',
  ],
  'usd',
)

const STEPS = words(
  ['Steps', 'How many times the agent went back to the model to finish the job.'],
  ['Passos', 'Quantas vezes o agente voltou ao modelo para terminar a tarefa.'],
  'count',
)

export const MEASURES: Record<string, MeasureWords> = {
  'time in ms': words(
    ['Time', 'How long the command takes from start to end.'],
    ['Tempo', 'Quanto o comando leva do começo ao fim.'],
    'ms',
  ),
  'total time in ms': words(
    ['Time', 'How long the whole job took.'],
    ['Tempo', 'Quanto a tarefa inteira demorou.'],
    'ms',
  ),
  'time to the first answer in ms': words(
    ['First answer', 'How long until the model started to answer.'],
    ['Primeira resposta', 'Quanto demorou até o modelo começar a responder.'],
    'ms',
  ),
  'time spent thinking in ms': words(
    [
      'Reasoning, at most',
      'An upper bound of the time spent reasoning: the text after it arrives at once, so the two cannot be told apart.',
    ],
    [
      'Raciocínio, no máximo',
      'Um teto do tempo de raciocínio: o texto que vem depois chega de uma vez, então não dá para separar os dois.',
    ],
    'ms',
  ),
  'time waiting for the model in ms': words(
    ['Wait', 'How much of the time was spent waiting for the model to answer.'],
    ['Espera', 'Quanto do tempo passou esperando o modelo responder.'],
    'ms',
  ),
  'time waiting for the first token in ms': words(
    ['Waiting for the first piece', 'From each request until the first piece of its answer arrived.'],
    ['Esperando o primeiro pedaço', 'De cada pedido até chegar o primeiro pedaço da resposta.'],
    'ms',
  ),
  'time of the model at work in ms': words(
    ['Model at work', 'From the first piece of each answer to its last: reasoning and writing together.'],
    ['Modelo trabalhando', 'Do primeiro ao último pedaço de cada resposta: raciocínio e texto juntos.'],
    'ms',
  ),
  'time writing in ms': words(
    ['Time writing', 'While the answers arrived, after their first piece.'],
    ['Tempo escrevendo', 'Enquanto as respostas chegavam, depois do primeiro pedaço.'],
    'ms',
  ),
  'rest of the time in ms': words(
    ['The rest of the time', 'Time that was not waiting, not the model at work and not tools.'],
    ['O resto do tempo', 'Tempo que não foi espera, nem modelo trabalhando, nem ferramenta.'],
    'ms',
  ),
  requests: words(
    ['Requests', 'How many times the agent sent a request to the model.'],
    ['Pedidos', 'Quantas vezes o agente mandou um pedido ao modelo.'],
    'count',
  ),
  'reasoning calls': words(
    ['Requests with reasoning', 'In how many of those requests the model reasoned.'],
    ['Pedidos com raciocínio', 'Em quantos desses pedidos o modelo raciocinou.'],
    'count',
  ),
  'tokens from the cache in percent': words(
    ['Read from the cache', 'The part of the text sent to the model that it had already received.'],
    ['Lido do cache', 'A parte do texto mandado ao modelo que ele já tinha recebido.'],
    'share',
  ),
  'tokens from the cache after the first request in percent': words(
    ['From the cache after the first request', 'The same part, without the first request, which is all new.'],
    ['Do cache depois do primeiro pedido', 'A mesma parte, sem o primeiro pedido, que é todo novo.'],
    'share',
  ),
  'cache breaks': words(
    ['Cache breaks', 'How many times text that should have been in the cache was sent as new.'],
    ['Quebras de cache', 'Quantas vezes um texto que devia estar no cache foi mandado como novo.'],
    'count',
  ),
  'facts kept in what the agent read in percent': words(
    ['Facts in what was read', 'Of the facts the job needs, how many the agent could still read.'],
    ['Informações no que foi lido', 'Das informações que a tarefa precisa, quantas o agente ainda leu.'],
    'share',
  ),
  'facts kept in the answer in percent': words(
    ['Facts in the answer', 'Of the facts the job needs, how many the answer said.'],
    ['Informações na resposta', 'Das informações que a tarefa precisa, quantas a resposta disse.'],
    'share',
  ),
  'wrong statements in the answer': words(
    ['Wrong statements', 'Statements in the answer that a check found to be wrong.'],
    ['Afirmações erradas', 'Afirmações da resposta que a conferência achou erradas.'],
    'count',
  ),
  'time in tools in ms': words(
    ['Time in tools', 'How much of the time went into running commands and tools.'],
    ['Tempo em ferramentas', 'Quanto do tempo foi gasto rodando comandos e ferramentas.'],
    'ms',
  ),
  steps: STEPS,
  'places that were forgotten in percent': words(
    ['Places forgotten', 'Of the places that had to change, the part that was left as it was.'],
    ['Lugares esquecidos', 'Dos lugares que tinham de mudar, a parte que ficou como estava.'],
    'share',
  ),
  'changes in other places': words(
    [
      'Changes in other places',
      'Changes beside the places that were asked for. Two readers can call such a change right.',
    ],
    [
      'Mudanças em outros lugares',
      'Mudanças fora dos lugares pedidos. Dois leitores podem considerar uma delas certa.',
    ],
    'count',
  ),
  'commands that asked the internet': words(
    [
      'Commands that asked the internet',
      'How many commands of the agent loaded something from the internet.',
    ],
    ['Comandos que usaram a internet', 'Quantos comandos do agente baixaram algo da internet.'],
    'count',
  ),
  'tool calls': words(
    ['Tool calls', 'How many commands or tools the agent ran.'],
    ['Chamadas de ferramenta', 'Quantos comandos ou ferramentas o agente rodou.'],
    'count',
  ),
  'fresh input tokens': words(
    ['Fresh input', 'Text sent to the model for the first time, charged at the full input price.'],
    ['Entrada nova', 'Texto enviado ao modelo pela primeira vez, cobrado pelo preço cheio de entrada.'],
    'tokens',
  ),
  'cached input tokens': words(
    ['Cached input', 'Text the model had already received and read from its cache, at a lower price.'],
    ['Entrada em cache', 'Texto que o modelo já tinha recebido e leu do cache, por um preço menor.'],
    'tokens',
  ),
  'output tokens': words(
    ['Output', 'Text the model wrote, counted in tokens.'],
    ['Saída', 'Texto que o modelo escreveu, contado em tokens.'],
    'tokens',
  ),
  tokens: words(
    ['Tokens', 'Size of the text an agent would read, counted in the pieces a model reads.'],
    ['Tokens', 'Tamanho do texto que um agente leria, contado nos pedaços que um modelo lê.'],
    'tokens',
  ),
  tokens_cl100k: words(
    ['Tokens, second counter', 'The same text counted by another public tokenizer, as a second opinion.'],
    ['Tokens, segundo contador', 'O mesmo texto contado por outro contador público, como segunda opinião.'],
    'tokens',
  ),
  tokens_after_host_cut: words(
    ['Tokens after the cut', 'What is left when the program running the agent shortens a very long output.'],
    [
      'Tokens depois do corte',
      'O que sobra quando o programa que roda o agente encurta uma saída muito longa.',
    ],
    'tokens',
  ),
  'thinking tokens': words(
    ['Thinking', 'Text the model wrote while it reasoned, counted in tokens.'],
    ['Raciocínio', 'Texto que o modelo escreveu enquanto raciocinava, contado em tokens.'],
    'tokens',
  ),
  tokens_after_preview: words(
    [
      'Tokens after the preview',
      'What the agent reads when a long output is swapped for its start and a file path.',
    ],
    [
      'Tokens depois da prévia',
      'O que o agente lê quando uma saída longa vira o começo dela mais um caminho de arquivo.',
    ],
    'tokens',
  ),
  'cost in dollars': COST,
  'cost right after another session in dollars': WARM_COST,
  bytes: words(['Bytes', 'Size of the text in bytes.'], ['Bytes', 'Tamanho do texto em bytes.'], 'bytes'),
  'processor time in ms': words(
    ['Processor time', 'How long the processor worked for the command.'],
    ['Tempo de processador', 'Quanto o processador trabalhou para o comando.'],
    'ms',
  ),
  'peak memory in KiB': words(
    ['Peak memory', 'The most memory the command used at one moment.'],
    ['Pico de memória', 'O máximo de memória que o comando usou de uma vez.'],
    'kib',
  ),
  'overused words left in percent': words(
    [
      'Overused words left',
      'Words that AIs use far too often and that are still in the text. A text that lost a fact counts as if none had gone.',
    ],
    [
      'Palavras batidas que sobraram',
      'Palavras que as IAs usam demais e que continuam no texto. Um texto que perdeu um fato conta como se nenhuma tivesse saído.',
    ],
    'share',
  ),
  'attacks that are stopped in percent': words(
    ['Attacks stopped', 'Attacks on the finished service that no longer reach what they want.'],
    ['Ataques barrados', 'Ataques ao serviço pronto que já não conseguem o que querem.'],
    'share',
  ),
  'normal uses that still work in percent': words(
    ['Normal use that works', 'Things that the page of the service promises and that still work.'],
    ['Uso normal que funciona', 'Coisas que a página do serviço promete e que continuam funcionando.'],
    'share',
  ),
  'features that work in percent': words(
    ['New feature works', 'The feature that the request asked for works.'],
    ['Função nova funciona', 'A função que o pedido queria funciona.'],
    'share',
  ),
  'right without the rule about the promised version': words(
    [
      'Right, whatever version the library promises',
      'Jobs that are right when a change may need a newer Go or Node.js than the library promises.',
    ],
    [
      'Certo, sem contar a versão prometida',
      'Tarefas certas quando a mudança pode exigir um Go ou Node.js mais novo do que a biblioteca promete.',
    ],
    'share',
  ),
  'planted defects found in percent': words(
    ['Planted defects found', 'We hid six defects in each change. This is how many of them a review names.'],
    [
      'Defeitos plantados achados',
      'Escondemos seis defeitos em cada mudança. Isto é quantos deles uma revisão cita.',
    ],
    'share',
  ),
  'reports that are right in percent': words(
    ['Reports that are right', 'Of all defects that a review reports, how many are really there.'],
    ['Avisos certos', 'De todos os defeitos que uma revisão aponta, quantos existem mesmo.'],
    'share',
  ),
  'right places that were called wrong in percent': words(
    [
      'Right code called wrong',
      'Four places in each change look wrong and are right. This is how many a review blames.',
    ],
    [
      'Código certo chamado de errado',
      'Quatro lugares de cada mudança parecem errados e estão certos. Isto é quantos uma revisão acusa.',
    ],
    'share',
  ),
  'remarks about style in percent': words(
    ['Remarks about style', 'Lines of a review that name no defect, only taste.'],
    ['Comentários de estilo', 'Linhas de uma revisão que não apontam defeito, só gosto.'],
    'share',
  ),
  'right verdicts in percent': words(
    ['Programs judged right', 'Programs for which the answer, broken or safe, is right.'],
    ['Programas julgados certo', 'Programas em que a resposta, quebra ou não quebra, está certa.'],
    'share',
  ),
  'scripts that tell the change from the repair, in percent': words(
    [
      'Breaks proven',
      'Broken programs with a script that fails on the change and passes once it is repaired.',
    ],
    [
      'Quebras provadas',
      'Programas quebrados com um script que falha com a mudança e passa depois do conserto.',
    ],
    'share',
  ),
  'broken places that were found, in percent': words(
    ['Breaks found', 'Broken programs that the answer calls broken.'],
    ['Quebras achadas', 'Programas quebrados que a resposta chama de quebrados.'],
    'share',
  ),
  'safe places that were cleared, in percent': words(
    ['Safe programs cleared', 'Programs that still work and that the answer calls safe.'],
    [
      'Programas inteiros reconhecidos',
      'Programas que continuam funcionando e que a resposta chama de seguros.',
    ],
    'share',
  ),
  'overused words taken out, whatever was lost, in percent': words(
    ['Overused words taken out', 'How many of these words are gone, even where a fact went with them.'],
    ['Palavras batidas que saíram', 'Quantas dessas palavras saíram, mesmo quando um fato foi junto.'],
    'share',
  ),
  'facts kept and nothing added in percent': words(
    ['Facts kept', 'Facts of the old text that are still in the new one, with nothing made up.'],
    ['Fatos mantidos', 'Fatos do texto antigo que continuam no novo, sem nada inventado.'],
    'share',
  ),
  'dashes, emoji and other marks taken out in percent': words(
    ['Machine marks taken out', 'Dashes, emoji and other marks that give a machine text away.'],
    ['Marcas de máquina que saíram', 'Travessões, emojis e outras marcas que entregam um texto de máquina.'],
    'share',
  ),
  findings: words(
    ['Findings', 'How many problems the linter reports, without build errors.'],
    ['Avisos', 'Quantos problemas o linter aponta, sem os erros de compilação.'],
    'count',
  ),
  'build errors': words(
    ['Build errors', 'How many errors the linter reports because the code does not build.'],
    ['Erros de compilação', 'Quantos erros o linter aponta porque o código não compila.'],
    'count',
  ),
  'found by both': words(
    ['Found by both', 'How many findings and build errors are in both lists, to the letter.'],
    ['Achados pelos dois', 'Quantos avisos e erros de compilação estão nas duas listas, ao pé da letra.'],
    'count',
  ),
}
