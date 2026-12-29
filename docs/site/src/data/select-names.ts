import type { Words } from './status.ts'

/**
 * The name of each call of our own program by its id, without the version that some of them end with. The English
 * one is the name that the program gives it. select.test.ts holds both against the table in select-calls.json.
 */
export const NAMES: Record<string, Words> = {
  'ai-memory': {
    en: 'ai-memory to remember what an earlier session learned',
    'pt-br': 'ai-memory para lembrar o que uma sessão anterior aprendeu',
  },
  'blame.lines': {
    en: '`git blame` with each commit once',
    'pt-br': '`git blame` com cada commit uma vez só',
  },
  'changes.diff': {
    en: '`git diff` with sign and line number once for each block',
    'pt-br': '`git diff` com sinal e número de linha uma vez por bloco',
  },
  'changes.show': {
    en: '`git show` with sign and line number once for each block',
    'pt-br': '`git show` com sinal e número de linha uma vez por bloco',
  },
  'flavors.json': {
    en: 'pasted JSON as tables, nothing lost',
    'pt-br': 'JSON colado como tabelas, sem perder nada',
  },
  'flavors-page': {
    en: 'flavors-page to read a web page',
    'pt-br': 'flavors-page para ler uma página web',
  },
  'graphify-2-callers.serena': {
    en: 'serena to find who calls a function',
    'pt-br': 'serena para achar quem chama uma função',
  },
  'graphify-2-callers.tokensave': {
    en: 'tokensave to find who calls a function',
    'pt-br': 'tokensave para achar quem chama uma função',
  },
  'graphify-2.serena': {
    en: 'serena to ask how a code base hangs together',
    'pt-br': 'serena para perguntar como as partes de um código se ligam',
  },
  'graphify-2.tokensave': {
    en: 'tokensave to ask how a code base hangs together',
    'pt-br': 'tokensave para perguntar como as partes de um código se ligam',
  },
  'lists.find': { en: '`find` with each folder once', 'pt-br': '`find` com cada pasta uma vez só' },
  'counts.wc': { en: '`wc -l` without the column', 'pt-br': '`wc -l` sem a coluna' },
  'history.log': {
    en: '`git log` with one line above each message',
    'pt-br': '`git log` com uma linha acima de cada mensagem',
  },
  'joined.lines': {
    en: 'short forms in a line of several commands',
    'pt-br': 'formas curtas numa linha com vários comandos',
  },
  'paths.ls-files': {
    en: '`git ls-files` with each folder once',
    'pt-br': '`git ls-files` com cada pasta uma vez só',
  },
  'search.git-grep': {
    en: '`git grep` with each path once',
    'pt-br': '`git grep` com cada caminho uma vez só',
  },
  'search.grep': { en: '`grep` with each path once', 'pt-br': '`grep` com cada caminho uma vez só' },
  'search.rg': { en: '`rg` with each path once', 'pt-br': '`rg` com cada caminho uma vez só' },
  'status.status': {
    en: '`git status --short` with each folder once',
    'pt-br': '`git status --short` com cada pasta uma vez só',
  },
  'lists.ls': { en: '`ls` with names beside each other', 'pt-br': '`ls` com os nomes lado a lado' },
  'agent-sessions.one-sentence': {
    en: 'the sentence "Follow YAGNI principles, and prefer one-liner solutions"',
    'pt-br': 'a frase "Follow YAGNI principles, and prefer one-liner solutions"',
  },
  'ast-grep.outline': { en: 'ast-grep on a Python file', 'pt-br': 'ast-grep em um arquivo Python' },
  'caveman.caveman': { en: 'the skill caveman', 'pt-br': 'a skill caveman' },
  'caveman.megacave': { en: 'the skill megacave', 'pt-br': 'a skill megacave' },
  'caveman.ultracave': { en: 'the skill ultracave', 'pt-br': 'a skill ultracave' },
  'claude-short.four-tools': {
    en: 'Claude Code with only Bash, Edit, Read and Write',
    'pt-br': 'Claude Code só com Bash, Edit, Read e Write',
  },
  'claude-short.gentle': {
    en: 'Claude Code without four unused tools, and its own skills listed by name',
    'pt-br': 'Claude Code sem quatro ferramentas sem uso, com as próprias skills só pelo nome',
  },
  codemod: {
    en: 'codemod to make the same change in many places',
    'pt-br': 'codemod para fazer a mesma mudança em muitos lugares',
  },
  comby: {
    en: 'comby to make the same change in many places',
    'pt-br': 'comby para fazer a mesma mudança em muitos lugares',
  },
  'difftastic.git-diff': {
    en: 'difftastic for `git diff` in two columns',
    'pt-br': 'difftastic em `git diff`, com duas colunas',
  },
  'difftastic.git-diff-inline': {
    en: 'difftastic for `git diff` in one column',
    'pt-br': 'difftastic em `git diff`, com uma coluna',
  },
  'esbuild.js-minify': { en: 'esbuild on a JavaScript file', 'pt-br': 'esbuild em um arquivo JavaScript' },
  'esbuild.js-whitespace': {
    en: 'esbuild on a JavaScript file (only spacing and comments)',
    'pt-br': 'esbuild em um arquivo JavaScript (só espaços e comentários)',
  },
  'esbuild.pasted-js': { en: 'esbuild on pasted JavaScript', 'pt-br': 'esbuild em JavaScript colado' },
  'find-short.names': { en: '`find` with short paths', 'pt-br': '`find` com caminhos curtos' },
  'git-short.diff': { en: 'a short `git diff`', 'pt-br': 'um `git diff` curto' },
  'git-short.log': { en: 'a short `git log`', 'pt-br': 'um `git log` curto' },
  'git-short.show': { en: 'a short `git show`', 'pt-br': 'um `git show` curto' },
  'git-short.status': { en: 'a short `git status`', 'pt-br': 'um `git status` curto' },
  'graphify.how-reaches': {
    en: 'Graphify for "how does this reach that?"',
    'pt-br': 'Graphify para "como isto chega naquilo?"',
  },
  'graphify.what-breaks': {
    en: 'Graphify for "what breaks when this changes?"',
    'pt-br': 'Graphify para "o que quebra quando isto muda?"',
  },
  'graphify.who-calls': {
    en: 'Graphify for "who calls this?"',
    'pt-br': 'Graphify para "quem chama isto?"',
  },
  'grep-short.tree': { en: '`git grep` for `grep -rn`', 'pt-br': '`git grep` no lugar de `grep -rn`' },
  'html-text.page': { en: 'a web page as plain text', 'pt-br': 'uma página web como texto puro' },
  'html-text.pasted-page': {
    en: 'a pasted web page as plain text',
    'pt-br': 'uma página web colada como texto puro',
  },
  'html-to-markdown.page': {
    en: 'html-to-markdown on a web page',
    'pt-br': 'html-to-markdown em uma página web',
  },
  'html-to-markdown.pasted-page': {
    en: 'html-to-markdown on a pasted web page',
    'pt-br': 'html-to-markdown em uma página web colada',
  },
  'jq.json-compact': { en: 'jq on a JSON file', 'pt-br': 'jq em um arquivo JSON' },
  'log.pasted-log': {
    en: 'a pasted log with each time once',
    'pt-br': 'um log colado com cada hora uma vez só',
  },
  'flavors-log': { en: 'flavors-log to read a log', 'pt-br': 'flavors-log para ler um log' },
  'jq.pasted-json': { en: 'jq on pasted JSON', 'pt-br': 'jq em JSON colado' },
  'ls-short.tree': { en: 'a short `ls -R`', 'pt-br': 'um `ls -R` curto' },
  'page.page': {
    en: 'a web page without its markup, texts and addresses kept',
    'pt-br': 'uma página web sem a marcação, com textos e endereços',
  },
  'page.pasted-page': {
    en: 'a pasted web page without its markup, texts and addresses kept',
    'pt-br': 'uma página web colada sem a marcação, com textos e endereços',
  },
  'ponytail.rules': { en: 'the skill ponytail', 'pt-br': 'a skill ponytail' },
  'rtk.diff': { en: 'rtk for `diff`', 'pt-br': 'rtk em `diff`' },
  'rtk.find': { en: 'rtk for `find`', 'pt-br': 'rtk em `find`' },
  'rtk.git-branch': { en: 'rtk for `git branch`', 'pt-br': 'rtk em `git branch`' },
  'rtk.git-diff': { en: 'rtk for `git diff`', 'pt-br': 'rtk em `git diff`' },
  'rtk.git-log': { en: 'rtk for `git log`', 'pt-br': 'rtk em `git log`' },
  'rtk.git-show': { en: 'rtk for `git show`', 'pt-br': 'rtk em `git show`' },
  'rtk.git-status': { en: 'rtk for `git status`', 'pt-br': 'rtk em `git status`' },
  'rtk.grep': { en: 'rtk for `grep`', 'pt-br': 'rtk em `grep`' },
  'rtk.ls': { en: 'rtk for `ls`', 'pt-br': 'rtk em `ls`' },
  'rtk.read': { en: 'rtk for `cat`', 'pt-br': 'rtk em `cat`' },
  'rtk.wc': { en: 'rtk for `wc -l`', 'pt-br': 'rtk em `wc -l`' },
  'toon.json': { en: 'TOON for a JSON file', 'pt-br': 'TOON em um arquivo JSON' },
  'toon.pasted-json': { en: 'TOON for pasted JSON', 'pt-br': 'TOON em JSON colado' },
  'wc-short.lines': { en: 'a short `wc -l`', 'pt-br': 'um `wc -l` curto' },
  yek: { en: 'yek to read a whole folder', 'pt-br': 'yek para ler uma pasta inteira' },
  'json-in-projects.yaml': {
    en: 'yq to read a JSON file in the test json-in-projects',
    'pt-br': 'yq para ler um arquivo JSON no teste json-in-projects',
  },
  'toon-json.yaml': {
    en: 'yq to read a JSON file in the test toon-json',
    'pt-br': 'yq para ler um arquivo JSON no teste toon-json',
  },
}

/** What a person is doing where a call helps, by the names of the program. */
export const CATEGORIES: Record<string, Words> = {
  'Web page': { en: 'Web page', 'pt-br': 'Página da web' },
  Data: { en: 'Data', 'pt-br': 'Dados' },
  Code: { en: 'Code', 'pt-br': 'Código' },
  'What you paste': { en: 'What you paste', 'pt-br': 'O que você cola' },
  'Start of the conversation': { en: 'Start of the conversation', 'pt-br': 'Começo da conversa' },
  'What Claude writes': { en: 'What Claude writes', 'pt-br': 'O que o Claude escreve' },
  'Command output': { en: 'Command output', 'pt-br': 'Saída de comandos' },
}

/** Why a call stands where it stands: the question of the rule that decided, by its name, and one sentence. */
export type Why = {
  reason: string
  said: Words
  /** The same in a few words, for a reason that only the program knows and the rule does not. */
  no?: Words
}

/** Every reason that the program can give, by its own English words. */
export const WHYS: Record<string, Why> = {
  'our own way, and fewer whole jobs were right with it': {
    reason: 'ours-fewer-right',
    said: {
      en: 'it is our own way, and fewer whole jobs were right with it',
      'pt-br': 'é um jeito nosso, e menos tarefas inteiras saíram certas com ele',
    },
  },
  proven: { reason: 'proven', said: { en: 'it is proven', 'pt-br': 'está comprovada' } },
  'it leaves something out, and whole jobs were still cheaper and as good': {
    reason: 'named-loss',
    said: {
      en: 'whole jobs were cheaper and as good, but something gets lost',
      'pt-br': 'as tarefas inteiras saíram mais baratas e tão certas quanto antes, mas algo se perde',
    },
  },
  'proven on the command, and not in whole jobs': {
    reason: 'candidate',
    said: {
      en: 'its output is shorter, and a whole job with it is not tested yet',
      'pt-br': 'a saída fica mais curta, e uma tarefa inteira com ela ainda não foi testada',
    },
  },
  'it won in whole jobs, and our way of calling it is not tested yet': {
    reason: 'own-way',
    said: {
      en: 'it won in our test, but whether Claude asks it at the right time is not tested yet; that test comes now',
      'pt-br':
        'ganhou no nosso teste, mas falta testar se o Claude pergunta na hora certa; esse teste vem agora',
    },
    no: {
      en: 'Won in our test, not tested yet whether Claude asks at the right time',
      'pt-br': 'Ganhou no teste, falta testar se o Claude pergunta na hora certa',
    },
  },
  'its test with whole jobs is not complete': {
    reason: 'first-part',
    said: {
      en: 'its test with whole jobs is not complete',
      'pt-br': 'o teste com tarefas inteiras ainda não terminou',
    },
  },
  'it loses something': {
    reason: 'no-quality',
    said: { en: 'something gets lost', 'pt-br': 'algo se perde' },
  },
  'no saving is proven': {
    reason: 'no-saving',
    said: { en: 'there is no clear saving', 'pt-br': 'não há economia clara' },
  },
  'whole jobs do not exclude a loss': {
    reason: 'not-held-in-whole-jobs',
    said: {
      en: 'whole jobs do not exclude a loss',
      'pt-br': 'as tarefas inteiras não excluem uma perda',
    },
  },
  'it makes whole jobs worse': {
    reason: 'loses-in-whole-jobs',
    said: { en: 'it loses in whole jobs', 'pt-br': 'as tarefas inteiras saem perdendo' },
  },
  'a simpler way is as good': {
    reason: 'simpler-way',
    said: { en: 'a simple way may do as well', 'pt-br': 'um jeito simples pode bastar' },
  },
  'another way of the same tool is better': {
    reason: 'better-side',
    said: { en: 'another setting saves more', 'pt-br': 'outra opção economiza mais' },
  },
  'its win could be luck': {
    reason: 'luck',
    said: { en: 'the win may be luck', 'pt-br': 'o ganho pode ser sorte' },
  },
  'its win hangs on one example': {
    reason: 'fragile',
    said: { en: 'one single example changes the answer', 'pt-br': 'um único exemplo muda a resposta' },
  },
  'only tested together with other things': {
    reason: 'mixed',
    said: { en: 'its test mixes several jobs', 'pt-br': 'o teste mistura várias tarefas' },
  },
  'too few examples': {
    reason: 'too-few',
    said: { en: 'there are too few examples', 'pt-br': 'há poucos exemplos' },
  },
  'it is not proven to remember better': {
    reason: 'no-better',
    said: {
      en: 'there are too few tests to say whether it remembers better than what Claude Code already has',
      'pt-br': 'há poucos testes para dizer se lembra melhor do que o que o Claude Code já tem',
    },
    no: { en: 'Too few tests to say', 'pt-br': 'Poucos testes para dizer' },
  },
  'Claude reads it as well, and no saving in whole jobs is proven': {
    reason: 'read-as-well',
    said: {
      en: 'Claude reads it as well, and a clear saving in whole jobs is missing',
      'pt-br': 'o Claude lê tão bem quanto, e falta uma economia clara em tarefas inteiras',
    },
    no: { en: 'You may switch it on', 'pt-br': 'Você pode ligar' },
  },
  'not tested': {
    reason: 'no-test',
    said: { en: 'it is not tested yet', 'pt-br': 'ainda não há teste' },
    no: { en: 'Not tested yet', 'pt-br': 'Ainda sem teste' },
  },
  'another way is on for the same command': {
    reason: 'taken',
    said: {
      en: 'another way is on for the same command',
      'pt-br': 'outro jeito já está ligado para o mesmo comando',
    },
    no: { en: 'Another way is on for this command', 'pt-br': 'Outro jeito já está ligado' },
  },
}
