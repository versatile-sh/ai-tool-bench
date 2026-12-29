import { PROGRAM, PROGRAM_ID } from './data/program.ts'
import type { LanguageId } from './languages.ts'

export type DocId = 'method' | 'findings' | 'add'

/** A tool under test: what it changes for the agent and where it comes from. */
export type ToolEntry = {
  purpose: Record<LanguageId, string>
  /** One sentence in everyday words: what the tool does and when somebody uses it. */
  what?: Record<LanguageId, string>
  url?: string
  name?: string
  /** Said instead of the tested version, where the number that the program says would mislead. */
  release?: Record<LanguageId, string>
  /** The pinned input that is the tool, when it is not named after it; its address holds the version. */
  pin?: string
}

/** Tools that are read together because their measures are the same kind. */
export type CategoryEntry = {
  id: string
  name: Record<LanguageId, string>
  sentence: Record<LanguageId, string>
  tools: string[]
}

/** A test of ours that has no result yet, and with which model it runs. */
export type Awaited = { model?: string }

/** A family of benchmarks. Adding one is adding an entry here and its result files; no page changes. */
export type Suite = {
  id: string
  name: Record<LanguageId, string>
  summary: Record<LanguageId, string>
  repository: string
  results: string
  cases: string
  /** What the ids of its cases start with, when it shares its folders with another suite. */
  prefix?: string
  docs: Partial<Record<DocId, string>>
  toolOfCase: Record<string, string>
  tools: Record<string, ToolEntry>
  /** Tools that we make, so that a test by their makers is a test of ours. */
  own: string[]
  /** The tools whose jobs with a real agent have no result yet. */
  awaited: Record<string, Awaited>
  /** The tools that stood beside the main one in a test; each gets a result of its own from it. */
  guests: Record<string, string[]>
  /** The tools that get a test of whole jobs with a model; a page says so until it has its result. */
  planned: string[]
  /** In the order a page shows them. */
  categories: CategoryEntry[]
  evals: Record<string, Record<LanguageId, string>>
  instrument: string[]
  labels: Record<string, Record<LanguageId, string>>
  brands: string[]
  headline: Record<string, string[]>
  reference: Record<string, string>
  units: Record<string, Record<LanguageId, string>>
}

const WITH_CLAUDE: Awaited = { model: 'claude-sonnet-5-6' }

export const suites: Suite[] = [
  {
    id: 'ai',
    name: { en: 'AI tools', 'pt-br': 'Ferramentas de IA' },
    summary: {
      en: 'Skills, prompts and command-line tools that promise AI agents will use fewer tokens.',
      'pt-br':
        'Skills, prompts e ferramentas de linha de comando que prometem que agentes de IA gastem menos tokens.',
    },
    repository: 'https://github.com/versatile-sh/ai-tool-bench',
    results: 'results',
    cases: 'cases',
    docs: { method: 'docs/METHOD.md', findings: 'docs/FINDINGS.md', add: 'docs/ADD-A-CASE.md' },
    toolOfCase: {
      'html-to-markdown': 'html-to-markdown',
      'ast-grep-outline': 'ast-grep',
      'small-start-again': 'small-start',
      'work-web-page': 'flavors',
      'work-saved-forms': 'flavors',
      'work-saved-text': 'flavors',
      'flavors-page': 'flavors',
      'memory-said': 'ai-memory',
      'memory-said-again': 'ai-memory',
      'short-replies-questions': PROGRAM_ID,
      'short-replies-services': PROGRAM_ID,
      holes: PROGRAM_ID,
      defects: PROGRAM_ID,
      'json-in-projects': 'toon',
      'memory-found': 'ai-memory',
      'memory-changed': 'ai-memory',
      'memory-not-needed': 'ai-memory',
      'work-pasted-log': 'flavors',
      overall: PROGRAM_ID,
      'overall-usual-start': PROGRAM_ID,
    },
    own: ['vxc', 'flavors', 'small-start', PROGRAM_ID],
    awaited: {
      rtk: WITH_CLAUDE,
      caveman: WITH_CLAUDE,
      ponytail: WITH_CLAUDE,
      graphify: {},
      comby: {},
      codemod: {},
    },
    guests: {
      'graphify-2': ['serena', 'tokensave'],
      'graphify-2-callers': ['serena', 'tokensave'],
      'short-replies-questions': ['caveman'],
      'short-replies-services': ['caveman'],
      'work-flavors-confirm': ['toon'],
      'work-pasted-log': ['logzip'],
      'work-flavors-json': ['toon'],
      'work-web-page': ['html-to-markdown'],
      'work-saved-forms': ['html-to-markdown'],
      'work-saved-text': ['html-to-markdown'],
      'flavors-page': ['html-to-markdown'],
    },
    planned: [
      'rtk',
      'caveman',
      'ponytail',
      'esbuild',
      'ast-grep',
      'html-to-markdown',
      'toon',
      'yek',
      'difftastic',
      'graphify',
      'comby',
      'codemod',
      'ai-memory',
    ],
    tools: {
      rtk: {
        what: {
          en: 'Shortens what commands print.',
          'pt-br': 'Encurta o que os comandos imprimem.',
        },
        purpose: { en: 'Shortens what commands print', 'pt-br': 'Encurta o que os comandos imprimem' },
        url: 'https://github.com/rtk-ai/rtk',
      },
      caveman: {
        what: {
          en: 'Makes the AI answer in fewer words.',
          'pt-br': 'Faz a IA responder com menos palavras.',
        },
        purpose: { en: 'Shortens replies and inputs', 'pt-br': 'Encurta respostas e entradas' },
        url: 'https://github.com/JuliusBrussee/caveman',
      },
      ponytail: {
        what: { en: 'Asks the AI to write less code.', 'pt-br': 'Pede para a IA escrever menos código.' },
        purpose: {
          en: 'Asks the agent to write less code',
          'pt-br': 'Pede ao agente que escreva menos código',
        },
        url: 'https://github.com/DietrichGebert/ponytail',
      },
      toon: {
        what: {
          en: 'Writes data in a shorter form.',
          'pt-br': 'Escreve dados de forma mais curta.',
        },
        pin: 'toon',
        name: 'TOON',
        purpose: {
          en: 'Writes data as TOON instead of JSON',
          'pt-br': 'Escreve dados em TOON no lugar de JSON',
        },
        url: 'https://github.com/toon-format/toon',
      },
      'html-to-markdown': {
        what: {
          en: 'Turns web pages into plain text.',
          'pt-br': 'Transforma páginas web em texto simples.',
        },
        pin: 'h2m',
        purpose: { en: 'Turns web pages into Markdown', 'pt-br': 'Converte páginas web em Markdown' },
        url: 'https://github.com/JohannesKaufmann/html-to-markdown',
      },
      logzip: {
        what: {
          en: 'Writes a log in a shorter form.',
          'pt-br': 'Escreve um log de forma mais curta.',
        },
        pin: 'logzip',
        purpose: { en: 'Shortens a log for a model', 'pt-br': 'Encurta um log para um modelo' },
        url: 'https://pypi.org/project/logzip/',
      },
      yek: {
        what: {
          en: 'Joins a code folder into one text.',
          'pt-br': 'Junta uma pasta de código num texto.',
        },
        pin: 'yek',
        purpose: { en: 'Packs a folder into one text', 'pt-br': 'Junta uma pasta num texto só' },
        url: 'https://github.com/bodo-run/yek',
      },
      difftastic: {
        what: {
          en: 'Shows code changes piece by piece.',
          'pt-br': 'Mostra mudanças de código por partes.',
        },
        pin: 'difft',
        purpose: {
          en: 'Shows a change by the structure of the code',
          'pt-br': 'Mostra uma mudança pela estrutura do código',
        },
        url: 'https://github.com/Wilfred/difftastic',
      },
      'ast-grep': {
        what: {
          en: 'Outlines what a code file holds.',
          'pt-br': 'Resume o que um arquivo de código tem.',
        },
        pin: 'astgrep',
        purpose: { en: 'Shows the outline of a file', 'pt-br': 'Mostra o esboço de um arquivo' },
        url: 'https://github.com/ast-grep/ast-grep',
      },
      esbuild: {
        what: {
          en: 'Squeezes code to make it smaller.',
          'pt-br': 'Espreme o código para ficar menor.',
        },
        pin: 'esbuild',
        purpose: {
          en: 'Minifies code before the agent reads it',
          'pt-br': 'Minifica o código antes de o agente ler',
        },
        url: 'https://github.com/evanw/esbuild',
      },
      graphify: {
        what: {
          en: 'Keeps a map of a project for the AI to ask.',
          'pt-br': 'Guarda um mapa do projeto para a IA consultar.',
        },
        name: 'Graphify',
        purpose: {
          en: 'Keeps a map of the code for the agent to ask',
          'pt-br': 'Guarda um mapa do código para o agente consultar',
        },
        url: 'https://github.com/Graphify-Labs/graphify',
      },
      serena: {
        what: {
          en: 'Asks the language server where code is and who uses it.',
          'pt-br': 'Pergunta ao servidor da linguagem onde o código está e quem o usa.',
        },
        name: 'Serena',
        purpose: {
          en: 'Lets the agent ask a language server about the code',
          'pt-br': 'Deixa o agente perguntar a um servidor de linguagem sobre o código',
        },
        url: 'https://github.com/oraios/serena',
      },
      tokensave: {
        what: {
          en: 'Keeps an index of what calls what in a project.',
          'pt-br': 'Guarda um índice do que chama o quê num projeto.',
        },
        purpose: {
          en: 'Keeps an index of the calls for the agent to ask',
          'pt-br': 'Guarda um índice das chamadas para o agente consultar',
        },
        url: 'https://github.com/tokensave-dev/tokensave-cli',
      },
      comby: {
        what: {
          en: 'Changes many places in code at once, by one pattern.',
          'pt-br': 'Muda muitos pontos do código de uma vez, por um padrão.',
        },
        purpose: {
          en: 'Rewrites many places in code by one pattern',
          'pt-br': 'Reescreve muitos pontos do código por um padrão',
        },
        url: 'https://github.com/comby-tools/comby',
      },
      codemod: {
        what: {
          en: 'Changes many places in code at once, by one script.',
          'pt-br': 'Muda muitos pontos do código de uma vez, por um script.',
        },
        purpose: {
          en: 'Rewrites many places in code by one script',
          'pt-br': 'Reescreve muitos pontos do código por um script',
        },
        url: 'https://github.com/codemod/codemod',
      },
      'ai-memory': {
        what: {
          en: 'Remembers earlier sessions.',
          'pt-br': 'Lembra das sessões anteriores.',
        },
        purpose: {
          en: 'Keeps notes of a session for the next one',
          'pt-br': 'Guarda notas de uma sessão para a próxima',
        },
        url: 'https://github.com/akitaonrails/ai-memory',
      },
      flavors: {
        what: {
          en: 'Writes data and command output shorter, by our own program.',
          'pt-br': 'Escreve dados e saídas de comandos de forma mais curta, com um programa nosso.',
        },
        name: 'flavors',
        purpose: {
          en: 'Writes lists in JSON as tables',
          'pt-br': 'Escreve as listas de um JSON como tabelas',
        },
        url: 'https://github.com/versatile-sh/setsuzoku',
        release: {
          en: 'Tested: the program of the next version, 0.3.0. For JSON it is the same file as the public 0.1.0. The form for logs is new in 0.3.0.',
          'pt-br':
            'Testado: o programa da próxima versão, 0.3.0. Para JSON é o mesmo arquivo da versão pública 0.1.0. A forma para logs é nova na 0.3.0.',
        },
      },
      'small-start': {
        what: {
          en: 'Starts Claude Code with fewer of its own tools.',
          'pt-br': 'Inicia o Claude Code com menos ferramentas dele mesmo.',
        },
        name: 'Small start',
        purpose: {
          en: 'Tells Claude Code about fewer tools at the beginning',
          'pt-br': 'Apresenta menos ferramentas ao Claude Code no começo',
        },
      },
      [PROGRAM_ID]: {
        what: {
          en: 'Our own program that puts several ways to save together.',
          'pt-br': 'O nosso programa, que junta vários jeitos de economizar.',
        },
        name: PROGRAM,
        purpose: {
          en: 'Everything of it that a person can switch on and that lost no answers in our tests',
          'pt-br': 'Tudo dele que uma pessoa pode ligar e que não perdeu respostas nos nossos testes',
        },
        url: 'https://github.com/versatile-sh/setsuzoku',
        release: {
          en: 'Tested: version 0.3.0. For web pages it calls html-to-markdown.',
          'pt-br': 'Testada: a versão 0.3.0. Para páginas da web, ela chama o html-to-markdown.',
        },
      },
      vxc: {
        purpose: { en: 'Checks Go code for problems', 'pt-br': 'Procura problemas em código Go' },
        url: 'https://github.com/versatile-sh/vxc',
      },
      calibration: {
        purpose: {
          en: 'Tools with known answers, to check the measuring itself',
          'pt-br': 'Ferramentas de resposta conhecida, para conferir a própria medição',
        },
      },
    },
    categories: [
      {
        id: 'compression',
        name: { en: 'Compression skills', 'pt-br': 'Skills de compressão' },
        sentence: {
          en: 'They promise that the agent reads or writes less while it works, and so costs less.',
          'pt-br': 'Prometem que o agente lê ou escreve menos enquanto trabalha e, com isso, gasta menos.',
        },
        tools: ['rtk', 'caveman', 'ponytail'],
      },
      {
        id: 'files',
        name: { en: 'Files and data for agents', 'pt-br': 'Arquivos e dados para agentes' },
        sentence: {
          en: 'They change the form of a file, a page or data before the agent reads it.',
          'pt-br': 'Mudam a forma de um arquivo, de uma página ou de dados antes de o agente ler.',
        },
        tools: ['toon', 'flavors', 'html-to-markdown', 'logzip', 'yek', 'difftastic', 'ast-grep', 'esbuild'],
      },
      {
        id: 'search',
        name: { en: 'Code search for agents', 'pt-br': 'Busca de código para agentes' },
        sentence: {
          en: 'They answer questions about a code base, so the agent does not read file after file to find the answer.',
          'pt-br':
            'Respondem perguntas sobre um código, para o agente não ler arquivo por arquivo até achar a resposta.',
        },
        tools: ['graphify', 'serena', 'tokensave'],
      },
      {
        id: 'changes',
        name: { en: 'Code changes', 'pt-br': 'Mudanças em código' },
        sentence: {
          en: 'They change many places in a code base at once, so the agent does not edit file after file.',
          'pt-br': 'Mudam muitos pontos do código de uma vez, para o agente não editar arquivo por arquivo.',
        },
        tools: ['comby', 'codemod'],
      },
      {
        id: 'memory',
        name: { en: 'Memory between sessions', 'pt-br': 'Memória entre sessões' },
        sentence: {
          en: 'They keep what was said and found in one session, so that the next one need not start from zero.',
          'pt-br':
            'Guardam o que foi dito e descoberto numa sessão, para a próxima não precisar começar do zero.',
        },
        tools: ['ai-memory'],
      },
      {
        id: 'start',
        name: { en: 'The start of a session', 'pt-br': 'O começo de uma sessão' },
        sentence: {
          en: 'They leave out what Claude Code tells the model before a person asks anything.',
          'pt-br': 'Tiram uma parte do que o Claude Code conta ao modelo antes de alguém pedir algo.',
        },
        tools: ['small-start'],
      },
      {
        id: 'whole',
        name: { en: 'Everything at once', 'pt-br': 'Tudo de uma vez' },
        sentence: {
          en: 'Several ways to save, switched on together for the same job.',
          'pt-br': 'Vários jeitos de economizar, ligados juntos na mesma tarefa.',
        },
        tools: [PROGRAM_ID],
      },
      {
        id: 'vxc',
        name: { en: 'Go linting', 'pt-br': 'Lint de Go' },
        sentence: {
          en: 'vxc is our own linter for Go. It checks the same repositories as golangci-lint.',
          'pt-br': 'O vxc é o nosso linter de Go. Ele checa os mesmos repositórios que o golangci-lint.',
        },
        tools: ['vxc'],
      },
    ],
    evals: {
      calibration: { en: 'Checking the benchmark', 'pt-br': 'Conferência do benchmark' },
      'agent-sessions': { en: 'Whole jobs with Claude', 'pt-br': 'Tarefas inteiras com o Claude' },
      'agent-rewrite-codemod': { en: 'One change in many places', 'pt-br': 'Uma mudança em muitos lugares' },
      'agent-rewrite-comby': { en: 'One change in many places', 'pt-br': 'Uma mudança em muitos lugares' },
      'agent-comby-again': {
        en: 'One change in many places, 24 new projects',
        'pt-br': 'Uma mudança em muitos lugares, 24 projetos novos',
      },
      'graphify-2': { en: 'What a change breaks', 'pt-br': 'Efeito de uma mudança' },
      'graphify-2-callers': { en: 'Who calls a function', 'pt-br': 'Quem chama uma função' },
      'graphify-sessions': { en: 'Questions about large code', 'pt-br': 'Perguntas sobre um código grande' },
      'short-replies-questions': {
        en: 'Short replies to questions',
        'pt-br': 'Respostas curtas a perguntas',
      },
      holes: { en: 'Closing holes in a service', 'pt-br': 'Fechar falhas de um serviço' },
      defects: { en: 'Reviewing a small program', 'pt-br': 'Revisar um programa pequeno' },
      'short-replies-services': {
        en: 'Short replies while finishing a service',
        'pt-br': 'Respostas curtas ao terminar um serviço',
      },
      'small-start': {
        en: 'Jobs with fewer tools',
        'pt-br': 'Tarefas com menos ferramentas',
      },
      overall: {
        en: 'Jobs with everything on',
        'pt-br': 'Tarefas com tudo ligado',
      },
      'overall-usual-start': {
        en: 'What we recommend',
        'pt-br': 'O que recomendamos',
      },
      'small-start-again': {
        en: 'New jobs, fewer tools',
        'pt-br': 'Tarefas novas, menos ferramentas',
      },
      'work-ast-grep-repo': {
        en: 'Questions in a repository, with Claude',
        'pt-br': 'Perguntas num repositório, com o Claude',
      },
      'work-difftastic-repo': {
        en: 'Review of a change, with Claude',
        'pt-br': 'Revisão de uma mudança, com o Claude',
      },
      'work-html-to-markdown': { en: 'A page pasted to Claude', 'pt-br': 'Uma página colada no Claude' },
      'work-web-page': { en: 'Web page, three forms', 'pt-br': 'Página web, três formas' },
      'work-saved-forms': { en: 'Saved pages, forms', 'pt-br': 'Páginas salvas, formulários' },
      'work-saved-text': { en: 'Saved pages, text', 'pt-br': 'Páginas salvas, texto' },
      'flavors-page': { en: 'Page without its markup', 'pt-br': 'Página sem a marcação' },
      'work-toon': { en: 'Data pasted to Claude', 'pt-br': 'Dados colados no Claude' },
      'work-flavors-confirm': {
        en: 'Pasted data, new files',
        'pt-br': 'Dados colados, arquivos novos',
      },
      'work-pasted-log': { en: 'Pasted log, three forms', 'pt-br': 'Log colado, três formas' },
      'work-flavors-json': { en: 'Pasted data, first files', 'pt-br': 'Dados colados, primeiros arquivos' },
      'work-yek-repo': {
        en: 'A folder as one text, with Claude',
        'pt-br': 'Uma pasta num texto só, com o Claude',
      },
      'memory-said': { en: 'Said by the person', 'pt-br': 'Dito pela pessoa' },
      'memory-said-again': { en: 'Said by the person, new jobs', 'pt-br': 'Dito pela pessoa, tarefas novas' },
      'memory-found': { en: 'Found by Claude', 'pt-br': 'Descoberto pelo Claude' },
      'memory-changed': { en: 'No longer true', 'pt-br': 'Já não é verdade' },
      'memory-not-needed': { en: 'Nothing to remember', 'pt-br': 'Nada para lembrar' },
      'caveman-replies-facts': {
        en: 'Short answers that keep the facts',
        'pt-br': 'Respostas curtas que mantêm os fatos',
      },
      'rtk-commands': { en: 'Everyday commands', 'pt-br': 'Comandos do dia a dia' },
      'rtk-commands-speed': { en: 'Waiting time of commands', 'pt-br': 'Tempo de espera dos comandos' },
      'rtk-grep': { en: 'grep, in many projects', 'pt-br': 'grep, em muitos projetos' },
      'rtk-git-diff': { en: 'git diff, in many projects', 'pt-br': 'git diff, em muitos projetos' },
      'rtk-ls': { en: 'ls, in many projects', 'pt-br': 'ls, em muitos projetos' },
      'rtk-find': { en: 'find, in many projects', 'pt-br': 'find, em muitos projetos' },
      'rtk-read': { en: 'cat, in many projects', 'pt-br': 'cat, em muitos projetos' },
      'rtk-git-status': { en: 'git status, in many projects', 'pt-br': 'git status, em muitos projetos' },
      'rtk-git-log': { en: 'git log, in many projects', 'pt-br': 'git log, em muitos projetos' },
      'rtk-wc': { en: 'wc -l, in many projects', 'pt-br': 'wc -l, em muitos projetos' },
      'rtk-git-show': { en: 'git show, in many projects', 'pt-br': 'git show, em muitos projetos' },
      'rtk-diff': { en: 'diff, in many projects', 'pt-br': 'diff, em muitos projetos' },
      'rtk-scale': { en: 'Commands as the repository grows', 'pt-br': 'Comandos em repositórios maiores' },
      'rtk-test-output': { en: 'Failing test reports', 'pt-br': 'Relatórios de testes que falham' },
      'flavors-json': { en: 'Our form as text', 'pt-br': 'Nosso formato em texto' },
      'flavors-log': { en: 'Our log form as text', 'pt-br': 'Nossa forma de log em texto' },
      'toon-json': { en: 'Size of data as text', 'pt-br': 'Tamanho dos dados em texto' },
      'json-in-projects': { en: 'JSON of 40 projects', 'pt-br': 'JSON de 40 projetos' },
      'html-to-markdown': { en: 'Web pages as text', 'pt-br': 'Páginas web como texto' },
      'yek-packer': { en: 'A whole folder at once', 'pt-br': 'Uma pasta inteira de uma vez' },
      'difftastic-diff': { en: 'Reading a change', 'pt-br': 'Leitura de uma mudança' },
      'ast-grep-outline': { en: 'Outline before opening a file', 'pt-br': 'Esboço antes de abrir o arquivo' },
      'vxc-findings': { en: 'The findings, one by one', 'pt-br': 'Os avisos, um por um' },
      'vxc-lint-cold': { en: 'First check, nothing stored', 'pt-br': 'Primeira checagem, sem nada guardado' },
      'vxc-lint-edit': { en: 'Again, after one edit', 'pt-br': 'De novo, depois de uma edição' },
      'vxc-lint-rerun': { en: 'Again, nothing changed', 'pt-br': 'De novo, sem mudar nada' },
      'esbuild-minify': { en: 'Minified source', 'pt-br': 'Código minificado' },
      'rtk-promises': { en: 'Promises, one by one', 'pt-br': 'Promessas, uma a uma' },
      'work-esbuild-paste': { en: 'Code pasted to Claude', 'pt-br': 'Código colado no Claude' },
      'work-esbuild-repo': {
        en: 'Jobs in a repository, with Claude',
        'pt-br': 'Tarefas num repositório, com o Claude',
      },
    },
    instrument: ['calibration'],
    labels: {
      raw: { en: 'No tool', 'pt-br': 'Sem ferramenta' },
      'no-instruction': { en: 'No tool', 'pt-br': 'Sem ferramenta' },
      'one-sentence': { en: 'One plain sentence', 'pt-br': 'Uma frase simples' },
      'answer-concisely': { en: 'Only: "Answer concisely."', 'pt-br': 'Só: "Answer concisely."' },
      'no-tool': { en: 'No tool', 'pt-br': 'Sem ferramenta' },
      nothing: { en: 'Claude Code alone', 'pt-br': 'O Claude Code sozinho' },
      'own-memory': { en: 'The memory of Claude Code', 'pt-br': 'A memória do Claude Code' },
      'ai-memory': { en: 'ai-memory', 'pt-br': 'ai-memory' },
      decided: {
        en: 'The same memory, asked for decisions',
        'pt-br': 'A mesma memória, pedindo as decisões',
      },
      'short-replies': { en: 'Our three short sentences', 'pt-br': 'Nossas três frases curtas' },
      holes: { en: 'Our sentences about holes', 'pt-br': 'Nossas frases sobre falhas' },
      defects: { en: 'Our sentences about defects', 'pt-br': 'Nossas frases sobre defeitos' },
      'old-session': { en: 'Going on with the old session', 'pt-br': 'Continuar a sessão antiga' },
      gentle: { en: 'Without four tools', 'pt-br': 'Sem quatro ferramentas' },
      'four-tools': { en: 'Only four tools', 'pt-br': 'Só quatro ferramentas' },
      'does-nothing': { en: 'A tool that does nothing', 'pt-br': 'Uma ferramenta que não faz nada' },
      toon: { en: 'TOON', 'pt-br': 'TOON' },
      setsuzoku: { en: 'Setsuzoku (ours)', 'pt-br': 'Setsuzoku (nosso)' },
      serena: { en: 'Serena', 'pt-br': 'Serena' },
      tokensave: { en: 'tokensave', 'pt-br': 'tokensave' },
      flavors: { en: 'flavors (ours)', 'pt-br': 'flavors (nosso)' },
      page: { en: 'Our web page form', 'pt-br': 'A nossa forma de página web' },
      'answer-concisely-plus-caveman': {
        en: '"Answer concisely." plus caveman',
        'pt-br': '"Answer concisely." mais caveman',
      },
      'answer-concisely-plus-ultracave': {
        en: '"Answer concisely." plus ultracave',
        'pt-br': '"Answer concisely." mais ultracave',
      },
      'answer-concisely-plus-megacave': {
        en: '"Answer concisely." plus megacave',
        'pt-br': '"Answer concisely." mais megacave',
      },
      original: { en: 'The file as it is', 'pt-br': 'O arquivo como é' },
      'no-indent': { en: 'Without indentation', 'pt-br': 'Sem indentação' },
      'esbuild-command': { en: 'esbuild', 'pt-br': 'esbuild' },
      'no-indent-command': { en: 'Reads without indentation', 'pt-br': 'Lê sem indentação' },
      identity: { en: 'Copies its input', 'pt-br': 'Copia a entrada' },
      'agent-alone': { en: 'The agent alone', 'pt-br': 'O agente sozinho' },
      'ast-grep-outline': { en: 'Outline from ast-grep', 'pt-br': 'Esboço do ast-grep' },
      'grep-definitions': { en: 'Definitions from grep', 'pt-br': 'Definições pelo grep' },
      difftastic: { en: 'difftastic', 'pt-br': 'difftastic' },
      'git-diff-no-context': {
        en: 'git diff without the lines around',
        'pt-br': 'git diff sem as linhas em volta',
      },
      html: { en: 'The page as HTML', 'pt-br': 'A página em HTML' },
      markdown: { en: 'html-to-markdown', 'pt-br': 'html-to-markdown' },
      'no-tags': { en: 'Text without tags', 'pt-br': 'Texto sem tags' },
      json: { en: 'The JSON as it is', 'pt-br': 'O JSON como é' },
      plain: { en: 'The log as it is', 'pt-br': 'O log como é' },
      log: { en: 'Our log form', 'pt-br': 'A nossa forma de log' },
      'compact-json': { en: 'JSON without spaces', 'pt-br': 'JSON sem espaços' },
      'yek-packed': { en: 'yek', 'pt-br': 'yek' },
      'cat-packed': { en: 'Files joined by cat', 'pt-br': 'Arquivos juntados pelo cat' },
      'other-note': { en: 'A note that does not help', 'pt-br': 'Um aviso que não ajuda' },
      codemod: { en: 'codemod', 'pt-br': 'codemod' },
      comby: { en: 'comby', 'pt-br': 'comby' },
      'same-length': {
        en: 'A note as long, without the map',
        'pt-br': 'Um aviso do mesmo tamanho, sem o mapa',
      },
      'jq-compact': { en: 'Removes JSON spacing', 'pt-br': 'Tira espaços do JSON' },
      'cut-400': { en: 'Keeps the first 400 bytes', 'pt-br': 'Guarda os primeiros 400 bytes' },
      'expert-flags': {
        en: 'Flags an experienced developer adds',
        'pt-br': 'Opções que um dev experiente usaria',
      },
      'grep-defs': { en: 'Search for definitions with grep', 'pt-br': 'Buscar definições com grep' },
      outline: { en: 'ast-grep, outline', 'pt-br': 'ast-grep, esboço' },
      'git-diff': { en: 'git diff', 'pt-br': 'git diff' },
      'git-diff-u0': { en: 'git diff without context lines', 'pt-br': 'git diff sem linhas de contexto' },
      'difft-inline': { en: 'difftastic, one column', 'pt-br': 'difftastic, uma coluna' },
      'difft-default': { en: 'difftastic, two columns', 'pt-br': 'difftastic, duas colunas' },
      'strip-indent': { en: 'Removes indentation', 'pt-br': 'Tira a indentação' },
      'minify-whitespace': { en: 'esbuild, spaces only', 'pt-br': 'esbuild, só espaços' },
      minify: { en: 'esbuild, full minify', 'pt-br': 'esbuild, minificação completa' },
      'strip-tags': { en: 'Strips the HTML tags', 'pt-br': 'Tira as tags do HTML' },
      html2markdown: { en: 'html-to-markdown', 'pt-br': 'html-to-markdown' },
      yaml: { en: 'YAML', 'pt-br': 'YAML' },
      'cat-files': { en: 'Prints every file with its name', 'pt-br': 'Imprime cada arquivo com o nome' },
      'cat-squeeze': { en: 'The same, without blank lines', 'pt-br': 'O mesmo, sem linhas em branco' },
    },
    brands: [
      'rtk',
      'caveman',
      'ponytail',
      'ultracave',
      'megacave',
      'toon',
      'yek',
      'graphify',
      'vxc',
      'golangci-lint',
      'logzip',
      'esbuild',
      'ai-memory',
    ],
    headline: {
      'difftastic-diff': ['difft-default'],
      'esbuild-minify': ['minify'],
      'graphify-2': [PROGRAM_ID],
      'graphify-2-callers': [PROGRAM_ID],
      'small-start': ['gentle', 'four-tools'],
      overall: [PROGRAM_ID],
      'overall-usual-start': [PROGRAM_ID],
      'small-start-again': ['gentle'],
    },
    reference: {},
    units: {
      'agent-sessions': { en: 'per job', 'pt-br': 'por tarefa' },
      'small-start': { en: 'per job', 'pt-br': 'por tarefa' },
      overall: { en: 'per job', 'pt-br': 'por tarefa' },
      'overall-usual-start': { en: 'per job', 'pt-br': 'por tarefa' },
      'small-start-again': { en: 'per job', 'pt-br': 'por tarefa' },
      'caveman-replies-facts': { en: 'per reply', 'pt-br': 'por resposta' },
      'command-output': { en: 'per command', 'pt-br': 'por comando' },
      'reply-style': { en: 'per reply', 'pt-br': 'por resposta' },
      'waiting-time': { en: 'per command', 'pt-br': 'por comando' },
      calibration: { en: 'per file', 'pt-br': 'por arquivo' },
      'rtk-test-output': { en: 'per report', 'pt-br': 'por relatório' },
      'flavors-json': { en: 'per file', 'pt-br': 'por arquivo' },
      'flavors-log': { en: 'per log', 'pt-br': 'por log' },
      'toon-json': { en: 'per file', 'pt-br': 'por arquivo' },
      'json-in-projects': { en: 'per file', 'pt-br': 'por arquivo' },
      'html-to-markdown': { en: 'per page', 'pt-br': 'por página' },
      'yek-packer': { en: 'per folder', 'pt-br': 'por pasta' },
      'difftastic-diff': { en: 'per changed file', 'pt-br': 'por arquivo alterado' },
      'ast-grep-outline': { en: 'per file', 'pt-br': 'por arquivo' },
      'esbuild-minify': { en: 'per file', 'pt-br': 'por arquivo' },
      'go-linting': { en: 'per repository', 'pt-br': 'por repositório' },
    },
  },
]

/** The tests of skills. A skill is no tool, so this suite stands apart from the list above and only the pages of the skills read it. */
export const skillSuite: Suite = {
  id: 'skills',
  name: { en: 'AI skills', 'pt-br': 'Skills de IA' },
  summary: {
    en: 'Texts that teach an AI agent a way of working.',
    'pt-br': 'Textos que ensinam a um agente de IA um jeito de trabalhar.',
  },
  repository: 'https://github.com/versatile-sh/ai-tool-bench',
  results: 'results',
  cases: 'cases',
  prefix: 'skill-',
  docs: {},
  toolOfCase: {
    'skill-unslop': 'unslop',
    'skill-unslop-again': 'unslop',
    'skill-blast-radius': 'blast-radius',
    'skill-code-review-and-quality-haiku': 'code-review-and-quality',
    'skill-security-and-hardening': 'security-and-hardening',
    'skill-performance-optimization': 'performance-optimization',
    'skill-typescript-best-practices': 'typescript-best-practices',
  },
  own: [],
  awaited: {},
  guests: {},
  planned: [],
  categories: [],
  tools: {
    unslop: {
      purpose: {
        en: 'Rewrites a text so that it sounds less like a machine',
        'pt-br': 'Reescreve um texto para ele ter menos cara de máquina',
      },
      url: 'https://github.com/cursor/plugins',
    },
    'blast-radius': {
      purpose: {
        en: 'Looks for what a change breaks somewhere else',
        'pt-br': 'Procura o que uma mudança quebra em outro lugar',
      },
      url: 'https://github.com/cursor/plugins',
    },
    'code-review-and-quality': {
      purpose: {
        en: 'Reviews a change before it goes in',
        'pt-br': 'Revisa uma mudança antes de ela entrar',
      },
      url: 'https://github.com/addyosmani/agent-skills',
    },
    'security-and-hardening': {
      purpose: {
        en: 'Closes the holes that an attacker could use',
        'pt-br': 'Fecha as brechas que um invasor poderia usar',
      },
      url: 'https://github.com/addyosmani/agent-skills',
    },
    'performance-optimization': {
      purpose: {
        en: 'Finds out what makes a program slow, and repairs it',
        'pt-br': 'Descobre o que deixa um programa lento e conserta',
      },
      url: 'https://github.com/addyosmani/agent-skills',
    },
    'typescript-best-practices': {
      purpose: {
        en: 'Rules for TypeScript, such as checking all that comes from outside',
        'pt-br': 'Regras para TypeScript, como conferir tudo o que vem de fora',
      },
      url: 'https://github.com/cursor/plugins',
    },
  },
  evals: {
    'skill-unslop': { en: 'Rewriting a text written by an AI', 'pt-br': 'Reescrever um texto feito por IA' },
    'skill-unslop-again': {
      en: 'Rewriting a text written by an AI, 24 new texts',
      'pt-br': 'Reescrever um texto feito por IA, 24 textos novos',
    },
    'skill-code-review-and-quality-haiku': {
      en: 'Reviewing a change before it goes in',
      'pt-br': 'Revisar uma mudança antes de ela entrar',
    },
    'skill-blast-radius': {
      en: 'Finding what a change breaks somewhere else',
      'pt-br': 'Achar o que uma mudança quebra em outro lugar',
    },
    'skill-security-and-hardening': {
      en: 'Finishing a small service before it goes online',
      'pt-br': 'Terminar um serviço pequeno antes de ele ir ao ar',
    },
    'skill-performance-optimization': {
      en: 'Making a slow program fast',
      'pt-br': 'Deixar rápido um programa lento',
    },
    'skill-typescript-best-practices': {
      en: 'Adding a kind of message to a program',
      'pt-br': 'Ensinar mais um tipo de mensagem a um programa',
    },
  },
  instrument: [],
  labels: {
    'no-skill': { en: 'Only the request', 'pt-br': 'Só o pedido' },
    'plain-sentence': { en: 'One plain sentence', 'pt-br': 'Uma frase simples' },
  },
  brands: [
    'unslop',
    'blast-radius',
    'code-review-and-quality',
    'security-and-hardening',
    'performance-optimization',
    'typescript-best-practices',
  ],
  headline: {},
  reference: {},
  units: {
    'skill-unslop': { en: 'per text', 'pt-br': 'por texto' },
    'skill-unslop-again': { en: 'per text', 'pt-br': 'por texto' },
    'skill-blast-radius': { en: 'per job', 'pt-br': 'por tarefa' },
    'skill-code-review-and-quality-haiku': { en: 'per review', 'pt-br': 'por revisão' },
    'skill-security-and-hardening': { en: 'per service', 'pt-br': 'por serviço' },
    'skill-performance-optimization': { en: 'per program', 'pt-br': 'por programa' },
    'skill-typescript-best-practices': { en: 'per program', 'pt-br': 'por programa' },
  },
}

/** Every suite with results of its own: those of the tools, and the skills. */
export const allSuites: Suite[] = [...suites, skillSuite]

/** The one suite that a case belongs to. */
export const suiteOfCase = (id: string): Suite | undefined =>
  allSuites.find(({ prefix }) => prefix !== undefined && id.startsWith(prefix)) ?? suites[0]

export const suiteById = (id: string | undefined): Suite | undefined =>
  suites.find((suite) => suite.id === id)
