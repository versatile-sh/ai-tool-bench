/** The Portuguese of the tests that look at one command alone. Their texts follow one pattern, so each sentence stands here once. */
const SENTENCES: Record<string, string> = {
  'One command output at a time, in 13 projects.': 'Uma saída de comando por vez, em 13 projetos.',
  'It does not measure what an agent does when information is missing.':
    'O teste não mede o que um agente faz quando falta informação.',
  'The outputs of one project count as one piece of evidence.':
    'As saídas de um mesmo projeto contam como uma evidência só.',
  'When rtk shortens a listing it names how many entries it left out and a command that brings them back; here those entries count as hidden.':
    'Quando o rtk encurta uma lista, ele diz quantas entradas tirou e qual comando as traz de volta. Aqui essas entradas contam como escondidas.',
  'A path may stand in the output as a folder and a name below it.':
    'Um caminho pode aparecer na saída como a pasta e, abaixo dela, o nome.',
  'Run one kind of command in many projects, three ways each (plain, with the flags an experienced developer would add, and through the tool), and compare what an agent would read.':
    'Rodar um tipo de comando em muitos projetos, de três jeitos (puro, com as opções que um desenvolvedor experiente usaria e pela ferramenta), e comparar o que um agente leria.',
  'One command per project: the main file as it was 40 commits ago against the main file of today.':
    'Um comando por projeto: o arquivo principal de 40 commits atrás contra o de hoje.',
  'Three commands per project: files of the main kind in the folder of the main file, every file there, and every file of the project whose name starts like the main file.':
    'Três comandos por projeto: os arquivos do tipo principal na pasta do arquivo principal, todos os arquivos dessa pasta e todos os arquivos do projeto cujo nome começa como o do arquivo principal.',
  'Three commands per project: the main file and the second one over 40 commits, and git diff --stat over 5 commits.':
    'Três comandos por projeto: o arquivo principal e o segundo ao longo de 40 commits, e git diff --stat ao longo de 5 commits.',
  'Three commands per project: git log -n 10, git log --oneline -n 40 and git log --stat -n 5.':
    'Três comandos por projeto: git log -n 10, git log --oneline -n 40 e git log --stat -n 5.',
  'Two commands per project: the newest commit with --stat, and what the last commit that changed the main file did to it.':
    'Dois comandos por projeto: o commit mais novo com --stat, e o que o último commit que mexeu no arquivo principal fez nele.',
  'One command per project: git status after the index went back 5 commits, so that all files of these commits are changed.':
    'Um comando por projeto: git status depois que o índice voltou 5 commits, para que todos os arquivos desses commits apareçam mudados.',
  'One hint of git is off on every side, because it appears only when the computer is slow.':
    'Um aviso do git fica desligado em todos os lados, porque só aparece quando o computador está lento.',
  'Three commands per project: grep -rn and grep -rl for the name of the main file in its folder, and grep -n for the word return in the main file.':
    'Três comandos por projeto: grep -rn e grep -rl pelo nome do arquivo principal na pasta dele, e grep -n pela palavra return no arquivo principal.',
  'Three commands per project: ls of the project, ls and ls -R of the folder of the main file.':
    'Três comandos por projeto: ls do projeto, ls e ls -R da pasta do arquivo principal.',
  'The three source files per project that most of its last 40 commits changed, of 1,500 to 30,000 characters.':
    'Os três arquivos de código por projeto em que mais commits dos últimos 40 mexeram, de 1.500 a 30.000 caracteres.',
  'Two commands per project: wc -l of the main file, and of the three source files that most of the last 40 commits changed.':
    'Dois comandos por projeto: wc -l do arquivo principal, e dos três arquivos de código em que mais commits dos últimos 40 mexeram.',
  'The main file of a project is the source file in a folder that most of its last 40 commits changed, of 1,500 to 30,000 characters; the first name in the alphabet wins a tie.':
    'O arquivo principal de um projeto é o arquivo de código dentro de uma pasta em que mais commits dos últimos 40 mexeram, de 1.500 a 30.000 caracteres. No empate, vale o primeiro nome do alfabeto.',
  'The projects are the 13 repositories with 3 or more of the 111 issues in the public sessions that our commands come from (which ones: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), at the newest commit of 24 December 2026: Go, Java, Python, Rust and TypeScript.':
    'Os projetos são os 13 repositórios com 3 ou mais das 111 issues nas sessões públicas de onde vêm os nossos comandos (quais são: https://github.com/versatile-sh/ai-tool-bench/blob/main/docs/SOURCES.md#data-of-other-people), no commit mais novo de 24 de dezembro de 2026: Go, Java, Python, Rust e TypeScript.',
  'A 14th, stablyai/orca, is left out because its history has 5.8 GB.':
    'Um 14º, o stablyai/orca, fica de fora porque o histórico dele tem 5,8 GB.',
  'a program: it takes the facts of the original output and looks for each one in the shorter output.':
    'um programa: pega os fatos da saída original e procura cada um na saída mais curta.',
  'The facts are the lines that differ, from 12 characters on':
    'Os fatos são as linhas diferentes, a partir de 12 caracteres',
  'Each kind of fact is counted apart: folders below the one that was searched, and names':
    'Cada tipo de fato é contado à parte: pastas abaixo da que foi pesquisada, e nomes',
  'Each kind of fact is counted apart: file names and changed lines from 12 characters on, because a shorter one could be found by chance':
    'Cada tipo de fato é contado à parte: nomes de arquivo e linhas mudadas a partir de 12 caracteres, porque uma mais curta poderia ser achada por acaso',
  'Each kind of fact is counted apart: commit ids, authors, commit messages from 7 characters on, and changed files.':
    'Cada tipo de fato é contado à parte: códigos de commit, autores, mensagens de commit a partir de 7 caracteres e arquivos mudados.',
  'Dates are not compared, because every form writes them in its own way':
    'Datas não são comparadas, porque cada formato as escreve do seu jeito',
  'Each kind of fact is counted apart: commit id, author, message, file names and changed lines from 12 characters on':
    'Cada tipo de fato é contado à parte: código do commit, autor, mensagem, nomes de arquivo e linhas mudadas a partir de 12 caracteres',
  'The facts are the names of the files with their full path':
    'Os fatos são os nomes dos arquivos com o caminho completo',
  'Each kind of fact is counted apart: line numbers, lines from 12 characters on, folders below the one that was searched, and file names':
    'Cada tipo de fato é contado à parte: números de linha, linhas a partir de 12 caracteres, pastas abaixo da que foi pesquisada, e nomes de arquivo',
  'Each kind of fact is counted apart: folders below the one that was listed, and names':
    'Cada tipo de fato é contado à parte: pastas abaixo da que foi listada, e nomes',
  'The facts are the lines of text from 12 characters on':
    'Os fatos são as linhas de texto a partir de 12 caracteres',
  'Each kind of fact is counted apart: numbers and, with three files, the name that belongs to each.':
    'Cada tipo de fato é contado à parte: números e, com três arquivos, o nome que pertence a cada um.',
  'With one file the command itself names it, so only the number is a fact':
    'Com um arquivo só, o próprio comando já diz o nome, então só o número é um fato',
  'Documented flags of the same program make it shorter without hiding information.':
    'Opções documentadas do próprio programa encurtam a saída sem esconder informação.',
  'rtk makes it shorter than the flags an experienced developer already knows, without hiding information.':
    'O rtk encurta mais que as opções que um desenvolvedor experiente já conhece, sem esconder informação.',
}

const PATTERNS: [RegExp, (...found: string[]) => string][] = [
  [
    /^rtk ([\d.]+) on (.+), in (\d+) projects$/,
    (version, command, projects) => `rtk ${version} no ${command}, em ${projects} projetos`,
  ],
  [
    /^Does rtk make (.+) shorter in most projects, and is the information still there\?$/,
    (command) =>
      `O rtk deixa a saída do ${command} menor na maioria dos projetos, e a informação continua lá?`,
  ],
  [
    /^rtk makes (.+) shorter without hiding information\.$/,
    (command) => `O rtk encurta a saída do ${command} sem esconder informação.`,
  ],
  [
    /^Left out because the output is empty or longer than 30,000 characters: ([\w-]+(?:, [\w-]+)*)\.$/,
    (names) => `Ficaram de fora, porque a saída é vazia ou passa de 30.000 caracteres: ${names}.`,
  ],
  [
    /^Version tested: rtk ([\d.]+), with its default settings\.$/,
    (version) => `Versão testada: rtk ${version}, com a configuração padrão.`,
  ],
]

function sentencePt(english: string): string | undefined {
  if (english in SENTENCES) return SENTENCES[english]
  for (const [pattern, say] of PATTERNS) {
    const found = pattern.exec(english)
    if (found) return say(...found.slice(1))
  }
  return undefined
}

/** The Portuguese of a text whose every sentence is known here; undefined as soon as one is not. */
export function functionPt(english: string): string | undefined {
  const sentences = english.split(/(?<=[.?])\s+(?=[A-Z])/).map(sentencePt)
  return sentences.every((sentence) => sentence !== undefined) ? sentences.join(' ') : undefined
}
