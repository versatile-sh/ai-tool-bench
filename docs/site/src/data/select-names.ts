import type { Words } from './status.ts'

/**
 * The name of each call of our own program by its id, without the version that some of them end with. The English
 * one is the name that the program gives it. select.test.ts holds both against the table in select-calls.json.
 */
export const NAMES: Record<string, Words> = {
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
  'jq.pasted-json': { en: 'jq on pasted JSON', 'pt-br': 'jq em JSON colado' },
  'ls-short.tree': { en: 'a short `ls -R`', 'pt-br': 'um `ls -R` curto' },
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
  yq: { en: 'yq to read a JSON file', 'pt-br': 'yq para ler um arquivo JSON' },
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
  proven: { reason: 'proven', said: { en: 'it is proven', 'pt-br': 'está comprovada' } },
  'it leaves something out, and whole jobs were still cheaper and as good': {
    reason: 'named-loss',
    said: {
      en: 'whole jobs were cheaper and as good, but the text loses something',
      'pt-br': 'as tarefas inteiras saíram mais baratas e tão certas quanto antes, mas o texto perde algo',
    },
  },
  'proven on the command, and not in whole jobs': {
    reason: 'candidate',
    said: {
      en: 'the saving on the command is proven, and a test with whole jobs is missing',
      'pt-br': 'a economia no comando está comprovada, e falta um teste com tarefas inteiras',
    },
  },
  'it won in whole jobs, and our way of calling it is not tested yet': {
    reason: 'own-way',
    said: {
      en: 'it won in our test, but it is not proven yet that Claude asks it at the right time; that test comes now',
      'pt-br':
        'ganhou no nosso teste, mas falta provar que o Claude pergunta na hora certa; esse teste vem agora',
    },
    no: {
      en: 'Won in our test, not proven that Claude asks at the right time',
      'pt-br': 'Ganhou no teste, falta provar que o Claude pergunta na hora certa',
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
    said: { en: 'no saving is proven', 'pt-br': 'nenhuma economia está comprovada' },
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
  'not tested': {
    reason: 'no-test',
    said: { en: 'there is no test yet', 'pt-br': 'ainda não há teste' },
    no: { en: 'No test yet', 'pt-br': 'Ainda sem teste' },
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
