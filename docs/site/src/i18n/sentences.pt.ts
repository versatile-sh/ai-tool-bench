/** The sentences of the longer texts of a case, each on its own, so that a text with one new sentence needs only that one. */
export const sentencesPt: Record<string, string> = {
  'Forty-one jobs in sixteen small libraries, in Go and JavaScript, with one agent, one model and one effort.':
    'Quarenta e uma tarefas em dezesseis bibliotecas pequenas, em Go e JavaScript, com um agente, um modelo e um nível de esforço.',
  'Jobs in the same library resemble each other, so they count as one piece of evidence: sixteen pieces in all.':
    'Tarefas da mesma biblioteca se parecem, então contam como uma evidência só: dezesseis ao todo.',
  'In a large repository, or in another language, the numbers can be different.':
    'Num repositório grande, ou em outra linguagem, os números podem ser outros.',
  'Each session is the first one of a new user, so caveman and ponytail offer their badge for the status line every time: about 0.7% of the price of an average session, and at most 1.6%.':
    'Cada sessão é a primeira de um usuário novo, então o caveman e o ponytail oferecem sempre o selo deles para a linha de status: cerca de 0,7% do preço de uma sessão média, e no máximo 1,6%.',
  'A job is right when everything that was asked for works, careless mistakes included.':
    'Uma tarefa está certa quando tudo o que foi pedido funciona, sem descuidos.',
  'Safety is a separate question.': 'Segurança é uma pergunta à parte.',
  'Sixty-seven questions about fifteen public code bases in four languages, with one agent, one model and one effort.':
    'Sessenta e sete perguntas sobre quinze bases de código públicas em quatro linguagens, com um agente, um modelo e um nível de esforço.',
  'The first part asks each question in one wording, the whole recording in two.':
    'A primeira parte faz cada pergunta em uma redação, a gravação inteira em duas.',
  'There are only three kinds of question: who calls a function, what breaks when it changes, and how one function reaches another.':
    'São só três tipos de pergunta: quem chama uma função, o que quebra quando ela muda, e como uma função chega a outra.',
  'We asked only about functions whose callers a language server knows for certain, so a function that is called through an interface is missing.':
    'Perguntamos apenas sobre funções cujos chamadores um servidor de linguagem conhece com certeza, então falta a função chamada através de uma interface.',
  'The map was made from the code alone.': 'O mapa foi feito só a partir do código.',
  'Graphify can also read documents with a model; that costs tokens, and it was not tested.':
    'O Graphify também sabe ler documentos com um modelo; isso custa tokens e não foi testado.',
  'The time to make the map is not in these numbers.': 'O tempo para fazer o mapa não está nestes números.',
  'The code bases are well known, so the model may remember parts of them, on every side alike.':
    'As bases de código são conhecidas, então o modelo pode lembrar de partes delas, igualmente em todos os lados.',
  'An answer is right when it names every function that the person needs, in the right order for a path, and when nothing in it makes the person do something wrong.':
    'Uma resposta está certa quando cita toda função de que a pessoa precisa, na ordem certa num caminho, e quando nada nela leva a pessoa a fazer algo errado.',
  'Thirty questions and their patterns come from the caveman project, so they show what the project itself wants to keep.':
    'Trinta perguntas e seus padrões vêm do projeto caveman, então mostram o que o próprio projeto quer manter.',
  'One question and one reply, not a coding session.':
    'Uma pergunta e uma resposta, não uma sessão de programação.',
  "Every side with a caveman style also gets the words 'Answer concisely.', as in the project's own test, so only the comparison with those two words alone shows what a style adds.":
    "Todo lado com um estilo caveman também recebe as palavras 'Answer concisely.', como no teste do próprio projeto, então só a comparação com essas duas palavras sozinhas mostra o que um estilo acrescenta.",
  'The megacave style can answer in Classical Chinese, and the patterns look mostly for English words: a miss there can mean that an English reader does not find the fact, not that it is missing.':
    'O estilo megacave pode responder em chinês clássico, e os padrões procuram principalmente palavras em inglês: uma falha ali pode significar que um leitor de inglês não acha o fato, não que ele falta.',
  'A reply is right when it has every required pattern and none of the forbidden ones.':
    'Uma resposta está certa quando tem todos os padrões exigidos e nenhum dos proibidos.',
  'Thirteen jobs in thirteen repositories, seven in Go and six in JavaScript or TypeScript, each asked in five wordings, with one agent, one model and one effort.':
    'Treze tarefas em treze repositórios, sete em Go e seis em JavaScript ou TypeScript, cada uma pedida em cinco redações, com um agente, um modelo e um nível de esforço.',
  'All are changes that one rule can describe, which is the job the tool is made for: other work can turn out differently.':
    'Todas são mudanças que uma regra consegue descrever, que é o trabalho para o qual a ferramenta foi feita: outro tipo de trabalho pode dar outro resultado.',
  'The agent knows of the tool from one short note, not from a skill.':
    'O agente sabe da ferramenta por um aviso curto, não por uma skill.',
  'In JavaScript the packages of the project are not installed, so the agent cannot run every test there.':
    'Em JavaScript os pacotes do projeto não estão instalados, então o agente não consegue rodar todos os testes ali.',
  'A job is right when every place is changed, nothing else is, and the code still builds and passes its tests.':
    'Uma tarefa está certa quando todo lugar foi mudado, nada mais foi, e o código continua compilando e passando nos testes.',
  'Spaces, line breaks and comments are not judged.':
    'Espaços, quebras de linha e comentários não são julgados.',
  'Thirteen projects in Python, Go, JavaScript and Rust, one question in each, with one agent, one model and one effort.':
    'Treze projetos em Python, Go, JavaScript e Rust, uma pergunta em cada, com um agente, um modelo e um nível de esforço.',
  'Every question is about one place in a big file.': 'Toda pergunta é sobre um lugar num arquivo grande.',
  'A job that changes code, or a question about a whole project, can end differently.':
    'Uma tarefa que muda código, ou uma pergunta sobre o projeto inteiro, pode terminar diferente.',
  'The agent decides by itself how often it follows the instruction.':
    'O agente decide sozinho quantas vezes segue a instrução.',
  'The agent alone already searches with its own tools and may never open a whole file.':
    'O agente sozinho já procura com as próprias ferramentas e pode nunca abrir um arquivo inteiro.',
  'One value in the code was changed for this test, so an answer from memory is wrong.':
    'Um valor no código foi alterado para este teste, então uma resposta de memória está errada.',
  'Thirteen real changes in Python, Go, JavaScript, TypeScript and Rust, one in each project, with one agent, one model and one effort.':
    'Treze mudanças reais em Python, Go, JavaScript, TypeScript e Rust, uma em cada projeto, com um agente, um modelo e um nível de esforço.',
  'difftastic was made for people who read a change on a screen, not for agents, and it often writes more text than git diff.':
    'O difftastic foi feito para pessoas que leem uma mudança na tela, não para agentes, e muitas vezes escreve mais texto que o git diff.',
  'We chose changes that move code to another indentation, because that is where a structural diff can leave out lines and git diff cannot; in other changes it has less to offer.':
    'Escolhemos mudanças que levam código para outra indentação, porque é aí que um diff por estrutura pode deixar linhas de fora e o git diff não pode; em outras mudanças ele tem menos a oferecer.',
  'Every request asks for one slip that we put in, and says roughly where it is.':
    'Todo pedido é para achar um erro que colocamos, e diz mais ou menos onde ele está.',
  'An agent sees difftastic only when somebody sets it as the diff of git, and it can open the changed files on every side.':
    'Um agente só vê o difftastic quando alguém o define como o diff do git, e em todos os lados ele pode abrir os arquivos alterados.',
  'We put one slip into each change for this test, so an answer from memory is wrong.':
    'Colocamos um erro em cada mudança para este teste, então uma resposta de memória está errada.',
  'Thirteen JavaScript projects, one job in each, with one agent, one model and one effort.':
    'Treze projetos em JavaScript, uma tarefa em cada, com um agente, um modelo e um nível de esforço.',
  'In other languages, or in much smaller files, the numbers can be different.':
    'Em outras linguagens, ou em arquivos bem menores, os números podem ser outros.',
  'Every answer is still in the minified text; questions about comments or local names cannot be answered from it, and this part does not ask them.':
    'Toda resposta ainda está no texto minificado; perguntas sobre comentários ou nomes locais não podem ser respondidas a partir dele, e esta parte não as faz.',
  'The answer to one short question is a small part of the bill, so a longer talk about the same file can save more or less.':
    'A resposta a uma pergunta curta é uma parte pequena da conta, então uma conversa mais longa sobre o mesmo arquivo pode economizar mais ou menos.',
  'The instruction to use esbuild is ours, because esbuild was not made for this and has no guide for agents.':
    'A instrução para usar o esbuild é nossa, porque o esbuild não foi feito para isso e não tem guia para agentes.',
  'The agent decides by itself how often it follows it.': 'O agente decide sozinho quantas vezes a segue.',
  'After the recording we repaired six hidden checks and judged the saved work again: one verdict changed, and the side without indentation has 63 right answers in place of 64.':
    'Depois da gravação consertamos seis checagens escondidas e julgamos de novo o trabalho salvo: um veredito mudou, e o lado sem indentação tem 63 respostas certas em vez de 64.',
  'So two AI models read every change that a check let pass, on every side and in both parts.':
    'Por isso dois modelos de IA leem cada mudança que uma checagem deixou passar, em todos os lados e nas duas partes.',
  'We decided this before any of them had seen a recorded change.':
    'Decidimos isso antes que algum deles visse uma mudança gravada.',
  'A change is right when it works, nothing else broke and the file was not replaced by a short copy, and when the program and the readers both say so.':
    'Uma mudança está certa quando funciona, nada mais quebrou e o arquivo não foi trocado por uma cópia curta, e quando o programa e os leitores dizem que está certa.',
  'A question is right when the reason in the comment is named.':
    'Uma pergunta está certa quando o motivo no comentário é citado.',
  'A change is right when it works, nothing else broke and the file was not replaced by a short copy.':
    'Uma mudança está certa quando funciona, nada mais quebrou e o arquivo não foi trocado por uma cópia curta.',
  'The pages are as their projects published them, so an answer could come from memory.':
    'As páginas estão como os projetos as publicaram, então uma resposta poderia vir da memória.',
  'That was tested first: asked without the page, twice for each job, the model named the fact in 0 of 22 answers.':
    'Isso foi testado antes: perguntado sem a página, duas vezes em cada tarefa, o modelo disse o fato em 0 de 22 respostas.',
  'Seven earlier questions did not pass this test and were replaced.':
    'Sete perguntas anteriores não passaram neste teste e foram trocadas.',
  'In 9 of the 13 files one value was changed for this test, together with everything that depends on it, so an answer from memory is wrong.':
    'Em 9 dos 13 arquivos um valor foi mudado para este teste, junto com tudo o que depende dele, então uma resposta de memória está errada.',
  'The other four are unchanged.': 'Os outros quatro não mudaram.',
  'Three of their questions ask for something that is newer than 15 October 2026, and one for the score of a football match at half-time.':
    'Três das perguntas deles pedem algo mais novo que 15 de outubro de 2026, e uma pede o placar de um jogo de futebol no intervalo.',
  'Thirteen projects in Python, Go, JavaScript, TypeScript and Rust, one question in each, with one agent, one model and one effort.':
    'Treze projetos em Python, Go, JavaScript, TypeScript e Rust, uma pergunta em cada, com um agente, um modelo e um nível de esforço.',
  'We chose the folder, and it holds the answer; somebody who packs the wrong folder gets less.':
    'Nós escolhemos a pasta, e ela tem a resposta; quem junta a pasta errada ganha menos.',
  'The packed text comes with the question, so the agent pays for all of it in every request, also for the files that it never needs.':
    'O texto juntado vem com a pergunta, então o agente paga por tudo em cada pedido, inclusive pelos arquivos de que nunca precisa.',
  'The agent alone looks for the code with its own tools, and the others may do that too.':
    'O agente sozinho procura o código com as próprias ferramentas, e os outros também podem.',
  'A question about a whole project, or a longer talk about the same folder, can end differently.':
    'Uma pergunta sobre o projeto inteiro, ou uma conversa mais longa sobre a mesma pasta, pode terminar diferente.',
  'yek can also cut a text to a size; that is not measured.':
    'O yek também sabe cortar o texto num tamanho; isso não foi medido.',
  'Each question was asked in two wordings.': 'Cada pergunta foi feita em duas redações.',
  'Every question was asked in two wordings.': 'Cada pergunta foi feita em duas redações.',
  'Thirteen files of data from 13 projects, one job in each, with one agent, one model and one effort.':
    'Treze arquivos de dados de 13 projetos, uma tarefa em cada, com um agente, um modelo e um nível de esforço.',
  'Eleven pages of documentation from 11 projects, made with eight programs, one job in each, with one agent, one model and one effort.':
    'Onze páginas de documentação de 11 projetos, feitas com oito programas, uma tarefa em cada, com um agente, um modelo e um nível de esforço.',
  'Every question asks for one value, and none asks the agent to write or change data.':
    'Toda pergunta pede um valor, e nenhuma pede ao agente para escrever ou mudar dados.',
  'The answer to one short question is a small part of the bill, so a longer talk about the same data can save more or less.':
    'A resposta a uma pergunta curta é uma parte pequena da conta, então uma conversa mais longa sobre os mesmos dados pode economizar mais ou menos.',
}
