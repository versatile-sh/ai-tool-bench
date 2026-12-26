import type { Words } from '../data/status.ts'

/**
 * The short words of one test: what it asks, how it was run and what it leaves open. None of them states a
 * result, and none types a number: `{n}` is the count of items, `{model}` the model and `{v}` the tested version
 * of the tool, all filled from the data.
 */
export type Brief = { question: Words; how: Words; open: Words }

const brief = (question: [string, string], how: [string, string], open: [string, string]): Brief => ({
  question: { en: question[0], 'pt-br': question[1] },
  how: { en: how[0], 'pt-br': how[1] },
  open: { en: open[0], 'pt-br': open[1] },
})

const vxc = (question: [string, string], start: [string, string]): Brief =>
  brief(
    question,
    [
      `We ran vxc and golangci-lint on {n} public Go repositories, on the same machine, several times each. ${start[0]}`,
      `Rodamos o vxc e o golangci-lint em {n} repositórios Go públicos, na mesma máquina, várias vezes cada. ${start[1]}`,
    ],
    [
      'vxc is our own tool, so read this with that in mind. Some repositories are left out, most of them because their code does not build on the test machine. All those where an earlier check of the same versions had found a difference are among them.',
      'O vxc é nosso, então leia isto levando isso em conta. Alguns repositórios ficaram de fora, a maioria porque o código não compila na máquina de teste. Entre eles estão todos os que tinham dado alguma diferença numa checagem anterior das mesmas versões.',
    ],
  )

const command = (name: string): Brief =>
  brief(
    [`Does rtk make ${name} shorter without losing anything?`, `O rtk encurta o ${name} sem perder nada?`],
    [
      'We ran {n} commands in real projects three ways: plain, with flags that the command already has, and through rtk {v}. A program looked for every fact of the plain output in the other two.',
      'Rodamos {n} comandos em projetos reais de três jeitos: puro, com opções que o próprio comando já tem e pelo rtk {v}. Um programa procurou cada fato da saída pura nas outras duas.',
    ],
    [
      'We did not check whether an agent needed what got lost, or asked for it again.',
      'Não conferimos se um agente precisava do que se perdeu, nem se pediu de novo.',
    ],
  )

export const BRIEFS: Record<string, Brief> = {
  'rtk-grep': command('grep'),
  'rtk-git-diff': command('git diff'),
  'rtk-ls': command('ls'),
  'rtk-find': command('find'),
  'rtk-read': command('cat'),
  'rtk-git-status': command('git status'),
  'rtk-git-log': command('git log'),
  'rtk-wc': command('wc -l'),
  'rtk-git-show': command('git show'),
  'rtk-diff': command('diff'),
  'rtk-promises': brief(
    [
      'Does rtk keep what its project promises about each command?',
      'O rtk cumpre o que o projeto promete sobre cada comando?',
    ],
    [
      'We ran {n} commands in a container with and without rtk {v}. A program checked each promise on every command.',
      'Rodamos {n} comandos num container com e sem o rtk {v}. Um programa conferiu cada promessa em cada comando.',
    ],
    [
      'Only the commands that rtk changes count, and only what the program looks for can be found missing.',
      'Só contam os comandos que o rtk muda, e só pode faltar o que o programa procura.',
    ],
  ),
  'work-esbuild-paste': brief(
    [
      'When you paste code that esbuild made shorter, what changes for Claude?',
      'Quando você cola um código encurtado pelo esbuild, o que muda para o Claude?',
    ],
    [
      'We pasted {n} files as they are, minified by esbuild and without indentation, and asked {model} one question about each, several times. Two AI models read every answer without knowing which side it came from.',
      'Colamos {n} arquivos como são, minificados pelo esbuild e sem indentação, e fizemos ao {model} uma pergunta sobre cada um, várias vezes. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'JavaScript only, one model and one level of effort. Questions about comments or local names were not asked.',
      'Só JavaScript, um modelo e um nível de esforço. Não perguntamos sobre comentários nem nomes locais.',
    ],
  ),
  'work-esbuild-repo': brief(
    [
      'Does a whole job get cheaper when Claude is told to read code through esbuild?',
      'A tarefa inteira fica mais barata quando mandamos o Claude ler o código pelo esbuild?',
    ],
    [
      '{model} did {n} jobs in JavaScript projects: told to read through esbuild, told to read without indentation, and told neither. A program tested every change of code. Without knowing the side, two AI models read {read}.',
      'O {model} fez {n} tarefas em projetos JavaScript: mandado ler pelo esbuild, mandado ler sem indentação e sem nenhuma das duas. Um programa testou cada mudança de código. Sem saber o lado, dois modelos de IA leram {read}.',
    ],
    [
      'The instruction is ours, and the agent decided how often to follow it. JavaScript only and one model.',
      'A instrução é nossa, e o agente decidiu quantas vezes segui-la. Só JavaScript e um modelo.',
    ],
  ),
  'graphify-2': brief(
    [
      'Does a map of the code make it cheaper to ask what a change breaks, or how one function reaches another?',
      'Um mapa do código deixa mais barato perguntar o que uma mudança quebra, ou como uma função chega a outra?',
    ],
    [
      'We asked {model} the same {n} questions about public projects, each at the same time without a tool and with three tools that hold a map. AI models read every answer without knowing the side.',
      'Fizemos ao {model} as mesmas {n} perguntas sobre projetos públicos, cada uma ao mesmo tempo sem ferramenta e com três ferramentas que têm um mapa. Modelos de IA leram cada resposta sem saber o lado.',
    ],
    [
      'The map was ready before each session, and the time to build it is not counted. Setsuzoku is ours: we wrote it, and we measured it here.',
      'O mapa estava pronto antes de cada sessão, e o tempo para montá-lo não entra na conta. O Setsuzoku é nosso: nós o escrevemos e nós o medimos aqui.',
    ],
  ),
  'graphify-2-callers': brief(
    [
      'Does a map of the code make it cheaper to ask who calls a function?',
      'Um mapa do código deixa mais barato perguntar quem chama uma função?',
    ],
    [
      'We asked {model} the same {n} questions about public projects, each at the same time without a tool and with three tools that hold a map. AI models read every answer without knowing the side.',
      'Fizemos ao {model} as mesmas {n} perguntas sobre projetos públicos, cada uma ao mesmo tempo sem ferramenta e com três ferramentas que têm um mapa. Modelos de IA leram cada resposta sem saber o lado.',
    ],
    [
      'The map was ready before each session, and the time to build it is not counted. Setsuzoku is ours: we wrote it, and we measured it here.',
      'O mapa estava pronto antes de cada sessão, e o tempo para montá-lo não entra na conta. O Setsuzoku é nosso: nós o escrevemos e nós o medimos aqui.',
    ],
  ),
  'graphify-sessions': brief(
    [
      'Does a map of the code from Graphify make questions about a large project cheaper?',
      'Um mapa do código feito pelo Graphify deixa mais baratas as perguntas sobre um projeto grande?',
    ],
    [
      'We asked {model} the same {n} questions about large public projects: without a map, with a map from Graphify, and with as much added text that holds no map. Two AI models read every answer without knowing which side it came from.',
      'Fizemos ao {model} as mesmas {n} perguntas sobre projetos públicos grandes: sem mapa, com o mapa do Graphify e com a mesma quantidade de texto sem mapa nenhum. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'Only three kinds of question were asked, and the time to build the map is not counted.',
      'Só fizemos três tipos de pergunta, e o tempo para montar o mapa não entra na conta.',
    ],
  ),
  'work-ast-grep-repo': brief(
    [
      'Does it get cheaper when Claude is told to look at an ast-grep outline first?',
      'Fica mais barato quando mandamos o Claude olhar primeiro o esboço do ast-grep?',
    ],
    [
      '{model} answered {n} questions about big files: told to look at the outline of ast-grep first, told to list the definitions with grep first, and told neither. Two AI models read every answer without knowing which side it came from.',
      'O {model} respondeu {n} perguntas sobre arquivos grandes: mandado olhar primeiro o esboço do ast-grep, mandado listar primeiro as definições com o grep, e sem nenhuma das duas ordens. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'Every question is about one place in one file. A job that changes code can end differently. The guide of ast-grep also offers a skill for agents, which we did not test.',
      'Cada pergunta é sobre um ponto de um arquivo. Uma tarefa que muda código pode dar outro resultado. O guia do ast-grep também oferece uma skill para agentes, que não testamos.',
    ],
  ),
  'work-difftastic-repo': brief(
    [
      'Does Claude find a slip in a change for less when it sees the change through difftastic?',
      'O Claude acha um erro numa mudança gastando menos quando vê a mudança pelo difftastic?',
    ],
    [
      '{model} reviewed {n} real changes with one slip in each: shown with git diff, with difftastic, and with git diff without the lines around. Two AI models read every answer without knowing which side it came from.',
      'O {model} revisou {n} mudanças reais, cada uma com um erro escondido: mostradas com o git diff, com o difftastic e com o git diff sem as linhas em volta. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'difftastic was made for people who read on a screen, not for agents. We put the slips in ourselves.',
      'O difftastic foi feito para pessoas que leem na tela, não para agentes. Fomos nós que colocamos os erros.',
    ],
  ),
  'work-html-to-markdown': brief(
    [
      'Does Claude answer as well, for less, when a web page comes as Markdown?',
      'O Claude responde tão bem, gastando menos, quando a página vem em Markdown?',
    ],
    [
      'We handed {model} the same {n} pages of documentation as HTML, as Markdown from the tool and as text without tags, and asked one question about each. Two AI models read every answer without knowing which side it came from.',
      'Entregamos ao {model} as mesmas {n} páginas de documentação em HTML, em Markdown feito pela ferramenta e em texto sem as marcas do HTML, e fizemos uma pergunta sobre cada uma. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'Only pages of documentation, with one short question about each. Shops and news can behave differently.',
      'Só páginas de documentação, com uma pergunta curta sobre cada uma. Lojas e notícias podem se comportar de outro jeito.',
    ],
  ),
  'work-toon': brief(
    [
      'Does Claude answer as well, for less, when data comes as TOON and not as JSON?',
      'O Claude responde tão bem, gastando menos, quando os dados vêm em TOON e não em JSON?',
    ],
    [
      'We handed {model} the same {n} files of data as the JSON that a program wrote, as TOON and as JSON without spaces, and asked one question about each. Two AI models read every answer without knowing which side it came from.',
      'Entregamos ao {model} os mesmos {n} arquivos de dados no JSON que um programa escreveu, em TOON e em JSON sem espaços, e fizemos uma pergunta sobre cada um. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'Every question asks for one value, and none asks Claude to write or change data.',
      'Cada pergunta pede um valor só, e nenhuma pede para o Claude escrever ou mudar dados.',
    ],
  ),
  'work-flavors-confirm': brief(
    [
      'The first test of our own shorter form could still be luck. Does it save on files that no test had used?',
      'O primeiro teste do nosso formato mais curto ainda podia ser sorte. Ele economiza em arquivos que nenhum teste tinha usado?',
    ],
    [
      'We handed {model} the same {n} new files of data as the JSON of the project, as JSON without spaces, as TOON and as written by our own tool, and asked one question about each. Two AI models read every answer without knowing which side it came from.',
      'Entregamos ao {model} os mesmos {n} arquivos de dados novos no JSON do projeto, em JSON sem espaços, em TOON e escritos pela nossa própria ferramenta, e fizemos uma pergunta sobre cada um. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'The tool is our own. The files are test data and examples of popular projects, not the files of a person at work.',
      'A ferramenta é nossa. Os arquivos são dados de teste e exemplos de projetos populares, não os arquivos de uma pessoa no trabalho.',
    ],
  ),
  'work-flavors-json': brief(
    [
      'Does Claude answer as well, for less, when data comes in our own shorter form and not as JSON?',
      'O Claude responde tão bem, gastando menos, quando os dados vêm no nosso formato mais curto e não em JSON?',
    ],
    [
      'We handed {model} the same {n} files of data as the JSON that a program wrote, as JSON without spaces, as TOON and as written by our own tool, and asked one question about each. Two AI models read every answer without knowing which side it came from.',
      'Entregamos ao {model} os mesmos {n} arquivos de dados no JSON que um programa escreveu, em JSON sem espaços, em TOON e escritos pela nossa própria ferramenta, e fizemos uma pergunta sobre cada um. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'The tool is our own. Every question asks for one value, so longer work with the same data can save more or less.',
      'A ferramenta é nossa. Cada pergunta pede um valor só, então um trabalho mais longo com os mesmos dados pode economizar mais ou menos.',
    ],
  ),
  'work-yek-repo': brief(
    [
      'Is an answer cheaper when the whole folder comes in one text from yek?',
      'A resposta sai mais barata quando a pasta inteira vem num texto só, feito pelo yek?',
    ],
    [
      '{model} answered {n} questions that need several files: with the folder packed by yek, with the same files joined by one shell command, and looking for the files by itself. Two AI models read every answer without knowing which side it came from.',
      'O {model} respondeu {n} perguntas que precisam de vários arquivos: com a pasta empacotada pelo yek, com os mesmos arquivos juntados por um comando do terminal, e procurando os arquivos sozinho. Dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'We chose the folder, and it holds the answer. Somebody who packs the wrong folder gets less.',
      'Nós escolhemos a pasta, e a resposta está nela. Quem empacota a pasta errada ganha menos.',
    ],
  ),
  'agent-rewrite-comby': brief(
    [
      'Does comby make one change in many places cheaper for Claude?',
      'O comby deixa mais barato para o Claude fazer a mesma mudança em muitos lugares?',
    ],
    [
      '{model} made {n} changes in public projects, each in many places: alone, with a note about a program that does not help, and with comby. A program compared every place with the right result and ran the tests of the project.',
      'O {model} fez {n} mudanças em projetos públicos, cada uma em muitos lugares: sozinho, com um aviso sobre um programa que não ajuda, e com o comby. Um programa comparou cada lugar com o resultado certo e rodou os testes do projeto.',
    ],
    [
      'All are changes that one rule can describe, which is what the tool is made for. Other work can turn out differently.',
      'Todas são mudanças que uma regra só descreve, o trabalho para o qual a ferramenta foi feita. Outras tarefas podem dar outro resultado.',
    ],
  ),
  'agent-rewrite-codemod': brief(
    [
      'Does codemod make one change in many places cheaper for Claude?',
      'O codemod deixa mais barato para o Claude fazer a mesma mudança em muitos lugares?',
    ],
    [
      '{model} made {n} changes in public projects, each in many places: alone, with a note about a program that does not help, and with codemod. A program compared every place with the right result and ran the tests of the project.',
      'O {model} fez {n} mudanças em projetos públicos, cada uma em muitos lugares: sozinho, com um aviso sobre um programa que não ajuda, e com o codemod. Um programa comparou cada lugar com o resultado certo e rodou os testes do projeto.',
    ],
    [
      'All are changes that one rule can describe, which is what the tool is made for. Other work can turn out differently.',
      'Todas são mudanças que uma regra só descreve, o trabalho para o qual a ferramenta foi feita. Outras tarefas podem dar outro resultado.',
    ],
  ),
  'memory-said': brief(
    [
      'When only the person said what is needed, is more of the work right with ai-memory?',
      'Quando só a pessoa tinha dito o que é preciso, o ai-memory faz mais trabalho sair certo?',
    ],
    [
      'We played {n} jobs with {model}. Each began after the same recorded session, and at the same time in four ways: with nothing from it, with the memory of Claude Code, with ai-memory {v}, and by going on with that session. A program ran the finished code, and AI models read every change without knowing the side.',
      'Demos {n} tarefas ao {model}. Cada uma começou depois da mesma sessão gravada, ao mesmo tempo de quatro jeitos: sem nada dela, com a memória do Claude Code, com o ai-memory {v} e continuando aquela sessão. Um programa rodou o código pronto, e modelos de IA leram cada mudança sem saber o lado.',
    ],
    [
      'Few jobs, one model and one earlier session right before. What happens after a month of sessions was not tested.',
      'Poucas tarefas, um modelo e uma única sessão anterior, logo antes. O que acontece depois de um mês de sessões não foi testado.',
    ],
  ),
  'memory-found': brief(
    [
      'When Claude had already found the cause, does ai-memory save it from searching again?',
      'Quando o Claude já tinha achado a causa, o ai-memory evita que ele procure de novo?',
    ],
    [
      'We played {n} jobs with {model}. Each began after the same recorded session, and at the same time in four ways: with nothing from it, with the memory of Claude Code, with ai-memory {v}, and by going on with that session. A program ran the finished code, and AI models read every change without knowing the side.',
      'Demos {n} tarefas ao {model}. Cada uma começou depois da mesma sessão gravada, ao mesmo tempo de quatro jeitos: sem nada dela, com a memória do Claude Code, com o ai-memory {v} e continuando aquela sessão. Um programa rodou o código pronto, e modelos de IA leram cada mudança sem saber o lado.',
    ],
    [
      'Few jobs, one model and one earlier session right before. What happens after a month of sessions was not tested.',
      'Poucas tarefas, um modelo e uma única sessão anterior, logo antes. O que acontece depois de um mês de sessões não foi testado.',
    ],
  ),
  'memory-changed': brief(
    [
      'When the project changed since the last session, does an old memory spoil the work?',
      'Quando o projeto mudou depois da última sessão, uma memória velha estraga o trabalho?',
    ],
    [
      'We played {n} jobs with {model}. Each began after the same recorded session, and at the same time in four ways: with nothing from it, with the memory of Claude Code, with ai-memory {v}, and by going on with that session. A program ran the finished code, and AI models read every change without knowing the side.',
      'Demos {n} tarefas ao {model}. Cada uma começou depois da mesma sessão gravada, ao mesmo tempo de quatro jeitos: sem nada dela, com a memória do Claude Code, com o ai-memory {v} e continuando aquela sessão. Um programa rodou o código pronto, e modelos de IA leram cada mudança sem saber o lado.',
    ],
    [
      'Few jobs, one model and one earlier session right before. What happens after a month of sessions was not tested.',
      'Poucas tarefas, um modelo e uma única sessão anterior, logo antes. O que acontece depois de um mês de sessões não foi testado.',
    ],
  ),
  'memory-not-needed': brief(
    [
      'What does ai-memory cost when nothing from the last session is needed?',
      'Quanto custa o ai-memory quando nada da última sessão é preciso?',
    ],
    [
      'We played {n} jobs with {model}. Each began after the same recorded session, and at the same time in four ways: with nothing from it, with the memory of Claude Code, with ai-memory {v}, and by going on with that session. A program ran the finished code, and AI models read every change without knowing the side.',
      'Demos {n} tarefas ao {model}. Cada uma começou depois da mesma sessão gravada, ao mesmo tempo de quatro jeitos: sem nada dela, com a memória do Claude Code, com o ai-memory {v} e continuando aquela sessão. Um programa rodou o código pronto, e modelos de IA leram cada mudança sem saber o lado.',
    ],
    [
      'Few jobs, one model and one earlier session right before. What happens after a month of sessions was not tested.',
      'Poucas tarefas, um modelo e uma única sessão anterior, logo antes. O que acontece depois de um mês de sessões não foi testado.',
    ],
  ),
  'small-start': brief(
    [
      'Is a job cheaper when Claude Code starts with fewer tools?',
      'Uma tarefa sai mais barata quando o Claude Code começa com menos ferramentas?',
    ],
    [
      '{model} did the same {n} jobs in small libraries three ways at the same time: as Claude Code comes, without four tools that it never called before, and with only four tools. Tests that it never saw checked every change of code, and two AI models read every answer.',
      'O {model} fez as mesmas {n} tarefas em bibliotecas pequenas de três jeitos ao mesmo tempo: com o Claude Code como ele vem, sem quatro ferramentas que ele nunca tinha chamado e só com quatro ferramentas. Testes que ele nunca viu conferiram cada mudança de código, e dois modelos de IA leram cada resposta.',
    ],
    [
      'Small libraries, one model and one level of effort. These jobs cannot show what a person misses when a tool is gone.',
      'Bibliotecas pequenas, um modelo e um nível de esforço. Estas tarefas não mostram o que faz falta a uma pessoa quando uma ferramenta some.',
    ],
  ),
  'agent-sessions': brief(
    [
      'What does the tool change when Claude does a whole job?',
      'O que a ferramenta muda quando o Claude faz uma tarefa inteira?',
    ],
    [
      '{model} did the same {n} jobs in small libraries with and without the tool: questions about the code, repairs and new features. Tests that it never saw checked every change of code, and two AI models read every answer without knowing which side it came from.',
      'O {model} fez as mesmas {n} tarefas em bibliotecas pequenas, com e sem a ferramenta: perguntas sobre o código, consertos e funções novas. Testes que ele nunca viu conferiram cada mudança de código, e dois modelos de IA leram cada resposta sem saber de que lado ela vinha.',
    ],
    [
      'Small libraries, one model and one level of effort. In a large repository the numbers can be different.',
      'Bibliotecas pequenas, um modelo e um nível de esforço. Num repositório grande os números podem ser outros.',
    ],
  ),
  'caveman-replies-facts': brief(
    [
      'Do short answers keep the facts, and what do they save?',
      'Respostas curtas mantêm os fatos, e quanto economizam?',
    ],
    [
      'We put {n} questions to {model}: with no instruction, with “Answer concisely.” and with those words plus caveman. A program looked for the facts in every reply.',
      'Fizemos {n} perguntas ao {model}: sem instrução, com “Answer concisely.” e com essas palavras mais o caveman. Um programa procurou os fatos em cada resposta.',
    ],
    [
      'The questions come from the caveman project, so they show what it wants to keep. One question and one reply, not a coding session.',
      'As perguntas vêm do projeto caveman, então mostram o que ele quer manter. Uma pergunta e uma resposta, não uma sessão de código.',
    ],
  ),
  'rtk-commands': brief(
    [
      'What disappears when rtk shortens the output of everyday commands?',
      'O que some quando o rtk encurta a saída de comandos do dia a dia?',
    ],
    [
      'We ran {n} commands in a real project with and without rtk {v}. A program looked for the same file names, line numbers and other facts in both outputs.',
      'Rodamos {n} comandos num projeto real com e sem o rtk {v}. Um programa procurou os mesmos nomes de arquivo, números de linha e outros fatos nas duas saídas.',
    ],
    [
      'We did not check whether an agent needed the missing facts or asked for them again.',
      'Não conferimos se um agente precisava dos fatos que sumiram ou se pediu de novo.',
    ],
  ),
  'rtk-scale': brief(
    [
      'Does the effect of rtk grow with the size of the project?',
      'O efeito do rtk cresce com o tamanho do projeto?',
    ],
    [
      'We ran the same commands in small, medium and large projects with rtk {v}. A program counted what the agent would read and which facts stayed.',
      'Rodamos os mesmos comandos em projetos pequeno, médio e grande com o rtk {v}. Um programa contou o que o agente leria e quais fatos ficaram.',
    ],
    [
      'A few projects are examples of size, not a law. An agent that already cuts long output changes the picture.',
      'Poucos projetos são exemplos de tamanho, não uma regra. Um agente que já corta saídas longas muda o quadro.',
    ],
  ),
  'rtk-commands-speed': brief(
    [
      'Does an agent wait longer when its commands go through rtk?',
      'O agente espera mais quando os comandos passam pelo rtk?',
    ],
    [
      'We ran {n} commands many times with and without rtk {v} and timed them on one machine.',
      'Rodamos {n} comandos muitas vezes com e sem o rtk {v} e medimos o tempo numa só máquina.',
    ],
    [
      'Time differs between machines. It was recorded once, on a machine that was also doing other work.',
      'O tempo muda de uma máquina para outra. Foi medido uma vez, numa máquina que também fazia outras coisas.',
    ],
  ),
  'rtk-test-output': brief(
    [
      'Does the shorter test report still say what a person needs to repair the test?',
      'O relatório de teste mais curto ainda diz o que é preciso para consertar o teste?',
    ],
    [
      'We passed {n} saved test reports from the own examples of rtk through it. A program looked for each failing test, place, error and printed text.',
      'Passamos {n} relatórios de teste salvos, tirados dos exemplos do próprio rtk, pela ferramenta. Um programa procurou cada teste que falhou, o lugar, o erro e o texto impresso.',
    ],
    [
      'The maker of rtk chose the reports, and they are short. We did not test whether anyone then repairs the test.',
      'Quem faz o rtk escolheu os relatórios, e eles são curtos. Não testamos se alguém depois conserta o teste.',
    ],
  ),
  'flavors-json': brief(
    [
      'Is data written in our own form smaller than JSON without spacing and than TOON?',
      'Dados no nosso formato ficam menores que JSON sem espaços e que TOON?',
    ],
    [
      'We rewrote {n} public data files each way. A program looked for every value in the new text.',
      'Reescrevemos {n} arquivos de dados públicos de cada jeito. Um programa procurou cada valor no texto novo.',
    ],
    [
      'The program is ours, and its exam had already used these files. A value that is there does not mean a model reads it right.',
      'O programa é nosso, e o exame dele já tinha usado estes arquivos. O valor estar lá não quer dizer que um modelo leia certo.',
    ],
  ),
  'toon-json': brief(
    [
      'Is data written as TOON or as YAML smaller than JSON without spacing?',
      'Dados em TOON ou YAML ficam menores que JSON sem espaços?',
    ],
    [
      'We rewrote {n} public data files each way. A program looked for every value in the new text.',
      'Reescrevemos {n} arquivos de dados públicos de cada jeito. Um programa procurou cada valor no texto novo.',
    ],
    [
      'A value that is there does not mean a model reads it right. All files come from one collection.',
      'O valor estar lá não quer dizer que um modelo leia certo. Todos os arquivos vêm de uma só coleção.',
    ],
  ),
  'html-to-markdown': brief(
    [
      'Is a web page smaller as Markdown, and is the information still there?',
      'Uma página web fica menor em Markdown sem perder informação?',
    ],
    [
      'We converted {n} pages of the Python documentation each way. A program looked for titles, names, links and the start of each paragraph.',
      'Convertemos {n} páginas da documentação do Python de cada jeito. Um programa procurou títulos, nomes, links e o começo de cada parágrafo.',
    ],
    [
      'Clean documentation pages only. A shop page with scripts and adverts may behave differently.',
      'São só páginas limpas de documentação. Uma página de loja, com scripts e anúncios, pode se comportar de outro jeito.',
    ],
  ),
  'yek-packer': brief(
    [
      'Is a packed folder smaller than printing its files one by one?',
      'Uma pasta empacotada fica menor que imprimir os arquivos um a um?',
    ],
    [
      'We packed {n} folders of a large open project each way. A program looked for every file name and every longer line.',
      'Empacotamos {n} pastas de um grande projeto aberto de cada jeito. Um programa procurou cada nome de arquivo e cada linha mais longa.',
    ],
    [
      'The packer also puts files in order and splits large output. Neither is judged here, and no agent calls it by itself.',
      'O empacotador também ordena os arquivos e divide saídas grandes. Nada disso é avaliado aqui, e nenhum agente o chama sozinho.',
    ],
  ),
  'difftastic-diff': brief(
    [
      'Is a change shown by the structure of the code smaller than the output of git diff?',
      'Uma mudança mostrada pela estrutura do código fica menor que a saída do git diff?',
    ],
    [
      'We showed {n} changed files each way. A program looked for every longer changed line.',
      'Mostramos {n} arquivos alterados de cada jeito. Um programa procurou cada linha alterada mais longa.',
    ],
    [
      'A missing line may be hidden on purpose or shown in pieces. All changes come from one project.',
      'Uma linha que some pode estar escondida de propósito ou mostrada em pedaços. Todas as mudanças vêm de um só projeto.',
    ],
  ),
  'esbuild-minify': brief(
    [
      'How many tokens does minifying code save, and what is lost?',
      'Quantos tokens a minificação do código economiza, e o que se perde?',
    ],
    [
      'We minified {n} JavaScript files each way. A program looked for function names, calls, comments and texts.',
      'Minificamos {n} arquivos JavaScript de cada jeito. Um programa procurou nomes de funções, chamadas, comentários e textos.',
    ],
    [
      'Minified code cannot be used to change the original file, which this test does not measure.',
      'Código minificado não serve para alterar o arquivo original, o que este teste não mede.',
    ],
  ),
  'ast-grep-outline': brief(
    [
      'How much smaller is the outline of a file than the file?',
      'Quanto o esboço de um arquivo é menor que o arquivo?',
    ],
    [
      'We made the outline of {n} Python files with ast-grep and with a one-line search. A program looked for every class and function name.',
      'Fizemos o esboço de {n} arquivos Python com o ast-grep e com uma busca de uma linha. Um programa procurou cada nome de classe e de função.',
    ],
    [
      'An outline helps to choose what to read. It does not replace the file.',
      'O esboço ajuda a escolher o que ler. Ele não substitui o arquivo.',
    ],
  ),
  'vxc-findings': brief(
    [
      'Does vxc report the same findings as golangci-lint, to the letter?',
      'O vxc dá os mesmos avisos que o golangci-lint, ao pé da letra?',
    ],
    [
      'Both linters checked {n} public Go repositories with the same configuration. A program compared the two lists, finding by finding. The tested commit has the same program code as release {v}.',
      'Os dois linters checaram {n} repositórios Go públicos com a mesma configuração. Um programa comparou as duas listas, aviso por aviso. O commit testado tem o mesmo código de programa da versão {v}.',
    ],
    [
      'vxc is our own tool, so read this with that in mind. Where the code does not build on the test machine, both report only build errors, so those repositories say little about the rules. Nobody checked whether the findings are useful.',
      'O vxc é nosso, então leia isto levando isso em conta. Onde o código não compila na máquina de teste, os dois só mostram erros de compilação, então esses repositórios dizem pouco sobre as regras. Ninguém conferiu se os avisos são úteis.',
    ],
  ),
  'vxc-lint-cold': vxc(
    [
      'On a new build machine, does vxc find the same problems sooner?',
      'Numa máquina de build nova, o vxc acha os mesmos problemas antes?',
    ],
    ['Both started with nothing stored.', 'Os dois começaram sem nada guardado.'],
  ),
  'vxc-lint-edit': vxc(
    [
      'After a small edit, does vxc find the same problems sooner?',
      'Depois de uma pequena edição, o vxc acha os mesmos problemas antes?',
    ],
    [
      'Both had just checked the repository, then one line was added.',
      'Os dois tinham acabado de checar o repositório, e então entrou uma linha nova.',
    ],
  ),
  'vxc-lint-rerun': vxc(
    [
      'When nothing changed, does vxc give the same answer sooner?',
      'Quando nada mudou, o vxc dá a mesma resposta antes?',
    ],
    [
      'Both had just checked the same files, so they could use what they had stored.',
      'Os dois tinham acabado de checar os mesmos arquivos e podiam usar o que guardaram.',
    ],
  ),
  calibration: brief(
    ['Does the measuring itself work?', 'A própria medição funciona?'],
    [
      'We ran tools with known answers on {n} files: one that copies, one that removes spacing and one that cuts.',
      'Rodamos ferramentas de resposta conhecida em {n} arquivos: uma que copia, uma que tira espaços e uma que corta.',
    ],
    [
      'This proves the measuring, not any product. It says nothing about AI models.',
      'Isso prova a medição, não um produto. Não diz nada sobre modelos de IA.',
    ],
  ),
}
