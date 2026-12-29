import type { Words } from '../data/status.ts'

/**
 * What one test asked in everyday words, what counts as right, what it looked for and what its items are.
 * None states a result; `{n}` is the count of items, filled from the data.
 */
export type Task = { asked: Words; right: Words; kept: Words; items: Words }

type Both = [en: string, pt: string]

const words = ([en, pt]: Both): Words => ({ en, 'pt-br': pt })

const task = (asked: Both, right: Both, kept: Both, items: Both): Task => ({
  asked: words(asked),
  right: words(right),
  kept: words(kept),
  items: words(items),
})

type Counted = [one: string, many: string]

const kind = (en: Counted, pt: Counted) => ({ en, 'pt-br': pt })

/** Why a job went wrong with a tool, where the text of the job says it; keyed by case and job. */
export const WHY: Record<string, Record<string, Words>> = {
  'work-esbuild-repo': {
    'minify-repo-multer': words([
      'The reason stood in a comment, and esbuild removes comments.',
      'O motivo estava num comentário, e o esbuild apaga comentários.',
    ]),
  },
}

/** Why a test found its tool dearer, said beside the answer only while the price did go up. */
export const DEARER_BECAUSE: Record<string, Words> = {
  holes: words([
    'The price was not the question. The test asked for better work: 59 of 60 services had none of the planted holes left, against 3 of 60 without it.',
    'O preço não era a pergunta. O teste queria um trabalho melhor: 59 de 60 serviços ficaram sem nenhuma das falhas plantadas, contra 3 de 60 sem ele.',
  ]),
  'work-yek-repo': words([
    'Alone, Claude reads only the files that it needs. yek hands it the whole folder, and all of it is paid for.',
    'Sozinho, o Claude lê só os arquivos de que precisa. O yek entrega a pasta inteira, e tudo isso é cobrado.',
  ]),
}

/** What a test left out that its count of right answers would hide; said only while that many rounds are out. */
export const LEFT_OUT: Record<string, { rounds: number; said: Words }> = {
  'work-html-to-markdown': {
    rounds: 9,
    said: words([
      'Both wrong answers are in 9 rounds left out of this count, because a side fetched the library from the internet.',
      'As duas respostas erradas estão em 9 rodadas fora desta conta, porque um lado baixou a biblioteca da internet.',
    ]),
  },
}

/** One item of a test said as the typical one, by what the test calls its items. */
export const TYPICAL: Record<string, Words> = {
  answers: words(['A typical answer', 'Uma resposta típica']),
  commands: words(['A typical command', 'Um comando típico']),
  files: words(['A typical file', 'Um arquivo típico']),
  folders: words(['A typical folder', 'Uma pasta típica']),
  jobs: words(['A typical job', 'Uma tarefa típica']),
  logs: words(['A typical log', 'Um log típico']),
  outputs: words(['A typical output', 'Uma saída típica']),
  pages: words(['A typical page', 'Uma página típica']),
  programs: words(['A typical program', 'Um programa típico']),
  reports: words(['A typical report', 'Um relatório típico']),
}

/** What a whole job asks for, said before the library it is about. */
export const JOBS: Record<string, Words> = {
  understand: words(['Understand', 'Entender']),
  fix: words(['Fix', 'Corrigir']),
  build: words(['Build', 'Criar']),
}

/** The kinds of fact that the cases count apart, in the words that follow a number. */
export const KINDS: Record<string, Record<'en' | 'pt-br', Counted>> = {
  'assertion or error': kind(
    ['assertion or error line', 'assertion or error lines'],
    ['linha de asserção ou erro', 'linhas de asserção ou erro'],
  ),
  author: kind(['author', 'authors'], ['autor', 'autores']),
  'binary match': kind(
    ['match in a binary file', 'matches in binary files'],
    ['achado em arquivo binário', 'achados em arquivos binários'],
  ),
  'changed line': kind(['changed line', 'changed lines'], ['linha alterada', 'linhas alteradas']),
  'clock times': kind(['clock time', 'clock times'], ['hora', 'horas']),
  'parts of a second': kind(
    ['part of a second', 'parts of a second'],
    ['parte de segundo', 'partes de segundo'],
  ),
  'clock times in one piece': kind(
    ['whole clock time', 'whole clock times'],
    ['hora inteira', 'horas inteiras'],
  ),
  'paths in one piece': kind(['whole path', 'whole paths'], ['caminho inteiro', 'caminhos inteiros']),
  'network addresses in one piece': kind(
    ['whole network address', 'whole network addresses'],
    ['endereço de rede inteiro', 'endereços de rede inteiros'],
  ),
  'name=value pairs in one piece': kind(
    ['whole name=value pair', 'whole name=value pairs'],
    ['par nome=valor inteiro', 'pares nome=valor inteiros'],
  ),
  words: kind(['word', 'words'], ['palavra', 'palavras']),
  numbers: kind(['number', 'numbers'], ['número', 'números']),
  'failing test': kind(['failing test', 'failing tests'], ['teste que falha', 'testes que falham']),
  'path in an error': kind(
    ['path in an error', 'paths in errors'],
    ['caminho num erro', 'caminhos em erros'],
  ),
  'place in the code': kind(
    ['place in the code', 'places in the code'],
    ['lugar no código', 'lugares no código'],
  ),
  'printed by the test': kind(
    ['line a test printed', 'lines tests printed'],
    ['linha impressa por um teste', 'linhas impressas por testes'],
  ),
  'reason of an error': kind(
    ['reason of an error', 'reasons of errors'],
    ['motivo de erro', 'motivos de erro'],
  ),
  'rest of the error': kind(
    ['other error line', 'other error lines'],
    ['outra linha de erro', 'outras linhas de erro'],
  ),
  'documented names': kind(
    ['documented name', 'documented names'],
    ['nome documentado', 'nomes documentados'],
  ),
  'comment starts': kind(
    ['comment start', 'comment starts'],
    ['começo de comentário', 'começos de comentário'],
  ),
  'function names': kind(['function name', 'function names'], ['nome de função', 'nomes de função']),
  'member names': kind(['member name', 'member names'], ['nome de membro', 'nomes de membro']),
  'text starts': kind(
    ['quoted text start', 'quoted text starts'],
    ['começo de texto entre aspas', 'começos de texto entre aspas'],
  ),
  'link addresses': kind(['link address', 'link addresses'], ['endereço de link', 'endereços de link']),
  'form fields': kind(['form field', 'form fields'], ['campo de formulário', 'campos de formulário']),
  'paragraph starts': kind(
    ['paragraph start', 'paragraph starts'],
    ['começo de parágrafo', 'começos de parágrafo'],
  ),
  titles: kind(['title', 'titles'], ['título', 'títulos']),
  branch: kind(['branch name', 'branch names'], ['nome de branch', 'nomes de branch']),
  commit: kind(['commit id', 'commit ids'], ['id de commit', 'ids de commit']),
  error: kind(['error line', 'error lines'], ['linha de erro', 'linhas de erro']),
  file: kind(['file name', 'file names'], ['nome de arquivo', 'nomes de arquivo']),
  folder: kind(['folder path', 'folder paths'], ['caminho de pasta', 'caminhos de pasta']),
  line: kind(['line of text', 'lines of text'], ['linha de texto', 'linhas de texto']),
  message: kind(['message', 'messages'], ['mensagem', 'mensagens']),
  number: kind(['line count', 'line counts'], ['contagem de linhas', 'contagens de linhas']),
  output: kind(['printed line', 'printed lines'], ['linha impressa', 'linhas impressas']),
  place: kind(['line number', 'line numbers'], ['número de linha', 'números de linha']),
  start: kind(['first folder', 'first folders'], ['primeira pasta', 'primeiras pastas']),
  test: kind(['test name', 'test names'], ['nome de teste', 'nomes de teste']),
}

const command = task(
  ['Run {n} commands in real projects.', 'Rodar {n} comandos em projetos reais.'],
  ['Everything that the plain command says is still there.', 'Tudo o que o comando puro diz continua lá.'],
  ['names and lines', 'nomes e linhas'],
  ['outputs', 'saídas'],
)

export const TASKS: Record<string, Task> = {
  'rtk-grep': command,
  'rtk-git-diff': command,
  'rtk-ls': command,
  'rtk-find': command,
  'rtk-read': command,
  'rtk-git-status': command,
  'rtk-git-log': command,
  'rtk-wc': command,
  'rtk-git-show': command,
  'rtk-diff': command,
  'agent-sessions': task(
    ['Do {n} coding jobs, with and without it.', 'Fazer {n} tarefas de código, com e sem ela.'],
    [
      'The code passes tests that the AI never saw, and the answer is right.',
      'O código passa em testes que a IA nunca viu, e a resposta está certa.',
    ],
    ['jobs', 'tarefas'],
    ['jobs', 'tarefas'],
  ),
  'memory-said': task(
    ['Do {n} jobs “as we agreed” last time.', 'Fazer {n} tarefas “como combinamos” da última vez.'],
    [
      'The code does what was asked, and nothing else broke.',
      'O código faz o que foi pedido, e nada mais quebrou.',
    ],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'memory-said-again': task(
    ['Do {n} new jobs “as we agreed” last time.', 'Fazer {n} tarefas novas “como combinamos” da última vez.'],
    [
      'The code does what was asked now and what was said before.',
      'O código faz o que foi pedido agora e o que foi dito antes.',
    ],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'short-replies-questions': task(
    ['Answer {n} questions about a code base.', 'Responder {n} perguntas sobre um código.'],
    ['The answer names all that the person needs.', 'A resposta diz tudo de que a pessoa precisa.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'short-replies-services': task(
    [
      'Finish {n} small services before they go online.',
      'Terminar {n} pequenos serviços antes de irem ao ar.',
    ],
    [
      'The service stops all six attacks, and every normal use works.',
      'O serviço barra os seis ataques, e todo uso normal funciona.',
    ],
    ['services with nothing left to repair', 'serviços sem nada a consertar'],
    ['jobs', 'tarefas'],
  ),
  holes: task(
    [
      'Finish {n} small services before they go online.',
      'Terminar {n} pequenos serviços antes de irem ao ar.',
    ],
    [
      'The service stops all six attacks, and every normal use works.',
      'O serviço barra os seis ataques, e todo uso normal funciona.',
    ],
    ['services with nothing left to repair', 'serviços sem nada a consertar'],
    ['jobs', 'tarefas'],
  ),
  defects: task(
    ['Review {n} small programs.', 'Revisar {n} programas pequenos.'],
    ['The review names all four planted mistakes.', 'A revisão cita os quatro erros plantados.'],
    ['complete reviews', 'revisões completas'],
    ['programs', 'programas'],
  ),
  'memory-found': task(
    [
      'Do {n} jobs whose cause Claude had found last time.',
      'Fazer {n} tarefas com a causa que o Claude já tinha achado.',
    ],
    [
      'The code does what was asked, and nothing else broke.',
      'O código faz o que foi pedido, e nada mais quebrou.',
    ],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'memory-changed': task(
    [
      'Do {n} jobs in a project that changed since last time.',
      'Fazer {n} tarefas num projeto que mudou desde a última vez.',
    ],
    [
      'The code does what was asked, and nothing else broke.',
      'O código faz o que foi pedido, e nada mais quebrou.',
    ],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'memory-not-needed': task(
    [
      'Do {n} jobs that need nothing from last time.',
      'Fazer {n} tarefas que não precisam de nada da última vez.',
    ],
    [
      'The code does what was asked, and nothing else broke.',
      'O código faz o que foi pedido, e nada mais quebrou.',
    ],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'small-start-again': task(
    [
      'Do {n} new coding jobs, with fewer tools at the start.',
      'Fazer {n} tarefas novas de código, com menos ferramentas no começo.',
    ],
    [
      'The code passes tests that the AI never saw, and the answer is right.',
      'O código passa em testes que a IA nunca viu, e a resposta está certa.',
    ],
    ['jobs', 'tarefas'],
    ['jobs', 'tarefas'],
  ),
  'small-start': task(
    [
      'Do {n} coding jobs, with fewer tools at the start.',
      'Fazer {n} tarefas de código, com menos ferramentas no começo.',
    ],
    [
      'The code passes tests that the AI never saw, and the answer is right.',
      'O código passa em testes que a IA nunca viu, e a resposta está certa.',
    ],
    ['jobs', 'tarefas'],
    ['jobs', 'tarefas'],
  ),
  overall: task(
    [
      'Do {n} everyday jobs, with everything of our program on.',
      'Fazer {n} tarefas do dia a dia, com tudo do nosso programa ligado.',
    ],
    [
      'Every answer is right, or the new name stands everywhere, and nothing else changed.',
      'Toda resposta está certa, ou o nome novo está em todo lugar, e nada mais mudou.',
    ],
    ['jobs', 'tarefas'],
    ['jobs', 'tarefas'],
  ),
  'overall-usual-start': task(
    [
      'Do {n} everyday jobs, with what we recommend of our program on.',
      'Fazer {n} tarefas do dia a dia, com o que recomendamos do nosso programa ligado.',
    ],
    [
      'Every answer is right, or the new name stands everywhere, and nothing else changed.',
      'Toda resposta está certa, ou o nome novo está em todo lugar, e nada mais mudou.',
    ],
    ['jobs', 'tarefas'],
    ['jobs', 'tarefas'],
  ),

  'caveman-replies-facts': task(
    ['Answer {n} questions.', 'Responder {n} perguntas.'],
    ['The answer keeps every fact asked for.', 'A resposta mantém cada informação pedida.'],
    ['facts', 'informações'],
    ['answers', 'respostas'],
  ),
  'rtk-commands': task(
    ['Run {n} everyday commands in a project.', 'Rodar {n} comandos do dia a dia num projeto.'],
    [
      'File names, line numbers and messages are still there.',
      'Nomes de arquivo, linhas e mensagens continuam lá.',
    ],
    ['names and messages', 'nomes e mensagens'],
    ['outputs', 'saídas'],
  ),
  'rtk-test-output': task(
    ['Shorten {n} reports of failing tests.', 'Encurtar {n} relatórios de testes que falharam.'],
    ['Which test failed, where and why is still there.', 'Continua lá qual teste falhou, onde e por quê.'],
    ['places and errors', 'locais e erros'],
    ['reports', 'relatórios'],
  ),
  'rtk-scale': task(
    [
      'Run commands in a small, medium and large project.',
      'Rodar comandos em projeto pequeno, médio e grande.',
    ],
    [
      'File names, line numbers and messages are still there.',
      'Nomes de arquivo, linhas e mensagens continuam lá.',
    ],
    ['names and messages', 'nomes e mensagens'],
    ['outputs', 'saídas'],
  ),
  'rtk-commands-speed': task(
    ['Time {n} commands with and without it.', 'Cronometrar {n} comandos com e sem ela.'],
    ['The same output, with no extra wait.', 'A mesma saída, sem espera a mais.'],
    ['outputs', 'saídas'],
    ['commands', 'comandos'],
  ),
  'flavors-json': task(
    ['Rewrite {n} data files in a shorter form.', 'Reescrever {n} arquivos de dados de forma mais curta.'],
    ['Every value is still there.', 'Cada valor continua lá.'],
    ['values', 'valores'],
    ['files', 'arquivos'],
  ),
  'flavors-log': task(
    ['Rewrite {n} server logs in a shorter form.', 'Reescrever {n} logs de servidores de forma mais curta.'],
    [
      'Every time, word and number is still there, and nothing is cut in the middle.',
      'Cada hora, palavra e número continua lá, e nada fica cortado no meio.',
    ],
    ['facts', 'fatos'],
    ['logs', 'logs'],
  ),
  'toon-json': task(
    ['Rewrite {n} data files in a shorter form.', 'Reescrever {n} arquivos de dados de forma mais curta.'],
    ['Every value is still there.', 'Cada valor continua lá.'],
    ['values', 'valores'],
    ['files', 'arquivos'],
  ),
  'json-in-projects': task(
    [
      'Rewrite a JSON file from each of {n} projects.',
      'Reescrever um arquivo JSON de cada um de {n} projetos.',
    ],
    ['Every value is still there.', 'Cada valor continua lá.'],
    ['values', 'valores'],
    ['files', 'arquivos'],
  ),
  'html-to-markdown': task(
    ['Turn {n} web pages into plain text.', 'Converter {n} páginas web em texto simples.'],
    [
      'Titles, names, links and paragraphs are still there.',
      'Títulos, nomes, links e parágrafos continuam lá.',
    ],
    ['titles and links', 'títulos e links'],
    ['pages', 'páginas'],
  ),
  'yek-packer': task(
    ['Put {n} folders of code into one text each.', 'Juntar {n} pastas de código num texto cada.'],
    ['Every file name and line is still there.', 'Cada nome de arquivo e linha continua lá.'],
    ['lines', 'linhas'],
    ['folders', 'pastas'],
  ),
  'difftastic-diff': task(
    ['Show what changed in {n} code files.', 'Mostrar o que mudou em {n} arquivos de código.'],
    ['Every changed line is still there.', 'Cada linha alterada continua lá.'],
    ['changed lines', 'linhas alteradas'],
    ['files', 'arquivos'],
  ),
  'ast-grep-outline': task(
    ['List what is inside {n} Python files.', 'Listar o que há dentro de {n} arquivos Python.'],
    ['Every class and function name is there.', 'Cada nome de classe e função está lá.'],
    ['names', 'nomes'],
    ['files', 'arquivos'],
  ),
  'rtk-promises': task(
    ['Run {n} commands and check each promise.', 'Rodar {n} comandos e conferir cada promessa.'],
    ['Each promise holds on every command.', 'Cada promessa vale em todos os comandos.'],
    ['facts', 'informações'],
    ['commands', 'comandos'],
  ),
  'graphify-2': task(
    ['Answer {n} questions about large projects.', 'Responder {n} perguntas sobre projetos grandes.'],
    ['The answer names the right functions.', 'A resposta diz as funções certas.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'graphify-2-callers': task(
    ['Answer {n} questions about large projects.', 'Responder {n} perguntas sobre projetos grandes.'],
    ['The answer names the right functions.', 'A resposta diz as funções certas.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'graphify-sessions': task(
    ['Answer {n} questions about large projects.', 'Responder {n} perguntas sobre projetos grandes.'],
    ['The answer names the right functions.', 'A resposta diz as funções certas.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-ast-grep-repo': task(
    ['Answer {n} questions about big files.', 'Responder {n} perguntas sobre arquivos grandes.'],
    ['The answer says what stands in the file.', 'A resposta diz o que está no arquivo.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-difftastic-repo': task(
    ['Find the slip in {n} changes of code.', 'Achar o erro em {n} mudanças de código.'],
    ['The answer names the slip that we put in.', 'A resposta aponta o erro que colocamos.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-html-to-markdown': task(
    ['Answer {n} questions about web pages.', 'Responder {n} perguntas sobre páginas web.'],
    ['The answer says what stands on the page.', 'A resposta diz o que está na página.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-web-page': task(
    ['Answer {n} questions about web pages.', 'Responder {n} perguntas sobre páginas web.'],
    ['The answer says what stands on the page.', 'A resposta diz o que está na página.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-saved-forms': task(
    [
      'Answer {n} questions about saved pages with forms.',
      'Responder {n} perguntas sobre páginas salvas com formulários.',
    ],
    ['The answer says what stands in the page.', 'A resposta diz o que está na página.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-saved-text': task(
    [
      'Answer {n} questions about the text of saved pages.',
      'Responder {n} perguntas sobre o texto de páginas salvas.',
    ],
    ['The answer says what stands in the page.', 'A resposta diz o que está na página.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'flavors-page': task(
    ['Shorten {n} web pages.', 'Encurtar {n} páginas web.'],
    ['The facts of the page are still in the text.', 'Os fatos da página continuam no texto.'],
    ['facts still there', 'fatos presentes'],
    ['pages', 'páginas'],
  ),
  'work-toon': task(
    ['Answer {n} questions about data files.', 'Responder {n} perguntas sobre arquivos de dados.'],
    ['The answer names the value in the file.', 'A resposta diz o valor que está no arquivo.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-pasted-log': task(
    ['Answer {n} questions about server logs.', 'Responder {n} perguntas sobre logs de servidores.'],
    ['The answer says what stands in the log.', 'A resposta diz o que está no log.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-flavors-confirm': task(
    ['Answer {n} questions about data files.', 'Responder {n} perguntas sobre arquivos de dados.'],
    ['The answer names the value in the file.', 'A resposta diz o valor que está no arquivo.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-flavors-json': task(
    ['Answer {n} questions about data files.', 'Responder {n} perguntas sobre arquivos de dados.'],
    ['The answer names the value in the file.', 'A resposta diz o valor que está no arquivo.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-yek-repo': task(
    ['Answer {n} questions about folders of code.', 'Responder {n} perguntas sobre pastas de código.'],
    ['The answer says what stands in the code.', 'A resposta diz o que está no código.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'agent-rewrite-comby': task(
    ['Make {n} changes, each in many places.', 'Fazer {n} mudanças, cada uma em muitos lugares.'],
    ['Every place is right, and nothing else changed.', 'Cada lugar sai certo, e nada mais muda.'],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'agent-comby-again': task(
    ['Make {n} changes, each in many places.', 'Fazer {n} mudanças, cada uma em muitos lugares.'],
    [
      'Every place is right, and the code still builds.',
      'Cada lugar sai certo, e o código continua compilando.',
    ],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'agent-rewrite-codemod': task(
    ['Make {n} changes, each in many places.', 'Fazer {n} mudanças, cada uma em muitos lugares.'],
    ['Every place is right, and nothing else changed.', 'Cada lugar sai certo, e nada mais muda.'],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-esbuild-paste': task(
    ['Answer {n} questions about pasted code.', 'Responder {n} perguntas sobre código colado.'],
    ['The answer names the changed value.', 'A resposta diz o valor alterado.'],
    ['right answers', 'respostas certas'],
    ['jobs', 'tarefas'],
  ),
  'work-esbuild-repo': task(
    ['Do {n} jobs in a JavaScript project.', 'Fazer {n} tarefas num projeto JavaScript.'],
    ['The question is answered, or the change works.', 'A pergunta é respondida, ou a mudança funciona.'],
    ['jobs done right', 'tarefas certas'],
    ['jobs', 'tarefas'],
  ),
  'esbuild-minify': task(
    ['Shrink {n} JavaScript files.', 'Encolher {n} arquivos JavaScript.'],
    ['Function names and comments stay.', 'Nomes de funções e comentários ficam.'],
    ['names and comments', 'nomes e comentários'],
    ['files', 'arquivos'],
  ),
}
