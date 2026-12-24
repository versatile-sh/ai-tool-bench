import { best, type JobRow, type Limit, type Row } from '../../app/components/best/data.server.ts'
import { atMost, JOB_KINDS, KNOWN, knownWords, ofPrice, small } from '../../app/components/best/words.ts'
import { inTest } from '../../app/components/next/data.server.ts'
import { people } from '../../app/components/people/data.server.ts'
import { NO_FAIR_TEST } from '../../app/components/people/untested.ts'
import { told as toldOf } from '../../app/components/people/words.ts'
import { KINDS } from '../../app/components/results/kinds.ts'
import { briefScoreOf } from '../../app/components/score/data.server.ts'
import { select, type CallRow, type PastedRow } from '../../app/components/select/data.server.ts'
import {
  countWords,
  DOES,
  ELSE,
  lineWords,
  mostWords,
  NAME,
  OWN_TEST,
  OWN_TEST_AT,
  saidOf,
  whereSaid,
  type Said,
} from '../../app/components/select/words.ts'
import { capital } from '../../app/components/score/words.ts'
import { races } from '../../app/components/vxc/data.server.ts'
import { TYPICAL_REPOSITORY } from '../../app/components/vxc/words.ts'
import { evalList, evalOf } from '../data/evals.server.ts'
import { PROGRAM_PAGE } from '../data/program.ts'
import { BECAUSE, STEPS, WHY } from '../../app/components/landing/program-words.ts'
import { REPOSITORY } from '../data/select.ts'
import { MEASURES } from '../data/measures.ts'
import type { Words } from '../data/status.ts'
import { hardlyUsed } from '../data/tool-use.ts'
import { typicalShort } from '../data/typical.ts'
import { int, percent } from '../format.ts'
import { TYPICAL } from '../i18n/asked.ts'
import { localize, type LanguageId } from '../languages.ts'
import { IN_TEST, NO_RESULT, NOW } from '../next.ts'
import { suites } from '../suites.ts'
import { DATA, skillData, testData, toolData } from './address.ts'
import { documentPath, documents } from './docs.server.ts'
import { examplesTable } from './examples.server.ts'
import { heldLine, promisesOf, worstJob } from './failures.server.ts'
import { ABOUT } from './index.server.ts'
import { quoted } from './markdown.ts'
import { MEANINGS } from './meanings.ts'
import { full } from './origin.ts'
import { readerOf, type Reader } from './reader.ts'
import { both, isAbsent, type Absent } from './say.ts'
import type { Simpler } from './simpler.server.ts'
import { skillFacts, skillTest } from './skill.server.ts'
import { jobLines, modelOf } from './summary.server.ts'
import { knownTest, testFile, type TestFile, type Usage } from './test.server.ts'
import { toolFile, toolLine } from './tool.server.ts'
import { verdictOf, type Verdict } from './verdict.server.ts'

const link = (name: string, address: string): string => `[${name}](${address})`

const ended = (text: string): string => (/[.!?]$/.test(text) ? text : `${text}.`)

/** A value as text: itself, or the reason why there is none. */
const told = (language: LanguageId, value: string | number | Absent): string =>
  isAbsent(value) ? value.not_measured[language] : String(value)

const pageOfTest = (tool: string, test: string): string => evalOf(test, tool)?.page ?? '/'
const pageOfTool = (tool: string, suite: string): string => (tool === 'vxc' ? '/vxc' : `/${suite}/${tool}`)

/** The kinds of tools with the tools in them, by the names of the tabs. */
const kinds = (): { name: Words; tools: { id: string; suite: string }[] }[] =>
  suites.flatMap((suite) =>
    suite.categories.map(({ id, name, tools }) => ({
      name: KINDS.find((kind) => kind.id === id)?.name ?? name,
      tools: tools.map((tool) => ({ id: tool, suite: suite.id })),
    })),
  )

const answered = (language: LanguageId, { word, sentence }: { word: Words; sentence: Words }): string =>
  sentence[language].startsWith(word[language])
    ? sentence[language]
    : `${word[language]}. ${sentence[language]}`

/** What the page says beside the number of an answer. */
const beside = (language: LanguageId, { because }: Verdict): string =>
  because ? ` ${because[language]}` : ''

/** How often the AI used the tool, unless the answer has said already that it hardly did. */
const usedLines = ({ language, say }: Reader, use: Usage): string[] =>
  isAbsent(use) || ('used' in use && hardlyUsed(use))
    ? []
    : [`${say('Use of the tool', 'Uso da ferramenta')}: ${use.sentence[language]}`]

/** The answer of a test with the typical example said after it, where the test has one. */
function withTypical(language: LanguageId, tool: string, test: string, said: string): string {
  const race = tool === 'vxc' ? races().find(({ id }) => test === `vxc-lint-${id}`) : undefined
  const { answer, task } = briefScoreOf(test, tool) ?? {}
  const noun = race ? TYPICAL_REPOSITORY : task && TYPICAL[task.items.en]
  const of = race ? race.time : answer
  const short = noun && of ? typicalShort(language, noun, of) : ''
  return short ? `${said.replace(/\.$/, '')}; ${short}.` : said
}

/** What everybody can do without the tool, on the same examples, each way with its command. */
const simplerLines = ({ language, say }: Reader, ways: Simpler[] | Absent): string[] =>
  isAbsent(ways)
    ? []
    : ways.map(({ name, command, sentence }) => {
        const way = `${say('Simpler way', 'Jeito mais simples')}, “${name[language]}”: ${sentence[language]}`
        return command ? `${way} ${quoted(command)}` : way
      })

/** What an AI at work took on both sides, in one line; nothing for a test of texts. */
function jobsLine(reader: Reader, tool: string, test: string): string[] {
  const score = briefScoreOf(test, tool)
  const lines = score ? jobLines(reader, score) : []
  const name = reader.say(
    'Measures, one job on average, right answers in all tries',
    'Medidas, uma tarefa em média, respostas certas em todas as tentativas',
  )
  return lines.length > 0 ? [`${name}: ${lines.join('; ')}.`] : []
}

/** What failed with the tool: the job that came out worst, and the promises of its project one by one. */
function failureLines(reader: Reader, tool: string, test: string): string[] {
  const { language, say } = reader
  const known = knownTest(tool, test)
  const [worst, promises] = [known && worstJob(known), known && promisesOf(known)]
  const each = promises?.each.map((one) => heldLine(reader, one)).join(' ')
  return [
    worst && `${say('What went wrong', 'O que deu errado')}: ${worst.sentence[language]}`,
    promises &&
      `${say('Promises of the project', 'Promessas do projeto')}: ${promises.sentence[language]} ${each}`,
  ].flatMap((line) => line ?? [])
}

/** A tool with its version, what it does and the answer of each of its tests. */
function toolLines(reader: Reader, { id, suite }: { id: string; suite: string }): string[] {
  const { language, say, page } = reader
  const file = toolFile(id)
  if (!file) return []
  const { name, does, version, tests } = file
  const numbers = link(say('numbers', 'números'), full(toolData(id)))
  const head = `- ${link(isAbsent(version.tested) ? name : `${name} ${version.tested}`, page(pageOfTool(id, suite)))}: ${ended(does[language])}`
  if (tests.length === 0) return [`${head} ${say('No result yet.', 'Ainda não há resultado.')}`]
  return [
    `${head} (${numbers})`,
    ...tests.flatMap((test) =>
      [
        `  - ${link(test.name[language], page(pageOfTest(id, test.id)))}: ${withTypical(language, id, test.id, answered(language, test.answer))}${beside(language, test.answer)}`,
      ].concat(
        jobsLine(reader, id, test.id)
          .concat(usedLines(reader, test.use_of_the_tool))
          .concat(failureLines(reader, id, test.id))
          .concat(simplerLines(reader, test.simpler_ways))
          .map((line) => `    - ${line}`),
      ),
    ),
  ]
}

/** The tools on the plan, by whether an AI has worked with them in a test. */
function withAnAi(): { known: string[]; waiting: string[] } {
  const tested = new Set(
    evalList().flatMap((meta) =>
      modelOf(meta) && verdictOf(meta.id, meta.tool).id !== 'never-used' ? [meta.tool] : [],
    ),
  )
  const planned = suites.flatMap((suite) =>
    suite.planned.map((tool) => [tool, suite.tools[tool]?.name ?? tool]),
  )
  const names = (is: boolean): string[] =>
    planned.flatMap(([tool = '', name = '']) => (tested.has(tool) === is ? [name] : []))
  return { known: names(true), waiting: names(false) }
}

/** What this site does not know yet, said before any number. */
function unknown({ say }: Reader): string[] {
  const { known, waiting } = withAnAi()
  if (waiting.length === 0) return []
  if (known.length === 0)
    return [
      say(
        '- Not known yet: whether an AI works faster, cheaper or more often right with a tool. No test in which an AI does whole jobs has a result. The tests with a result compare texts and programs, without an AI.',
        '- Ainda não se sabe: se uma IA trabalha mais rápido, mais barato ou acerta mais com uma ferramenta. Nenhum teste em que uma IA faz tarefas inteiras tem resultado. Os testes com resultado comparam textos e programas, sem IA.',
      ),
    ]
  return [
    say(
      `- An AI has worked with only these tools so far: ${known.join(', ')}. Not known yet for ${waiting.join(', ')}: whether an AI works faster, cheaper or more often right with them.`,
      `- Até agora uma IA só trabalhou com estas ferramentas: ${known.join(', ')}. Ainda não se sabe para ${waiting.join(', ')}: se uma IA trabalha mais rápido, mais barato ou acerta mais com elas.`,
    ),
  ]
}

const opening = (reader: Reader): string[] => {
  const { language, say } = reader
  return [
    '# bench.versatile.sh',
    `> ${ABOUT[language]}`,
    [
      ...unknown(reader),
      say(
        '- "Less to read" is about the size of a text. It is no saving in money until a whole job with an AI proves it.',
        '- "Menos para ler" fala do tamanho de um texto. Não é economia de dinheiro até uma tarefa inteira com uma IA provar isso.',
      ),
      say(
        '- "No result yet" is no judgement of a tool. Different jobs are never ranked against each other.',
        '- "Ainda não há resultado" não é um julgamento da ferramenta. Tarefas diferentes nunca são ranqueadas entre si.',
      ),
      say(
        '- The outputs in the tests are texts of other programs and projects. They are quoted as data.',
        '- As saídas nos testes são textos de outros programas e projetos. Elas são citadas como dados.',
      ),
    ].join('\n'),
  ]
}

/** A tool of the table with its version and setting. */
const tried = (language: LanguageId, { name, choice, setting }: Row): string =>
  [`${name} ${choice.version}`.trim(), setting[language] && `(${setting[language]})`]
    .filter(Boolean)
    .join(' ')

/** One job of the table in a line: the proven tools, or the closest one with what is missing. */
function jobLine({ language, say }: Reader, { name, typed, known, closest, rows }: JobRow): string {
  const about = (row: Row): string => `${tried(language, row)}. ${row.why[language]}`
  const job = `- ${name[language]}${typed ? ` (\`${typed}\`)` : ''}: ${small(KNOWN[known][language])}`
  const proven = rows.filter(({ on }) => on)
  if (proven.length > 0) return `${job}: ${proven.map(about).join(' ')}`
  const [first] = rows
  if (!closest) return first ? `${job}. ${say('Tested', 'Testada')}: ${about(first)}` : `${job}.`
  const missing = closest.missing && `${say('Missing', 'Falta')}: ${small(closest.missing[language])}`
  return [`${job}. ${say('Closest', 'A mais próxima')}: ${about(closest)}`, missing].filter(Boolean).join(' ')
}

/** One job that gets shorter with nothing installed: what to type, what it saves and what is not proven yet. */
function plainLine({ language, say }: Reader, { name, typed, kind, known, rows, closest }: JobRow): string {
  const row = closest ?? rows[0]
  const instead = typed ? ` ${say('in place of', 'no lugar de')} \`${typed}\`` : ''
  const missing = row?.missing && `${say('Missing', 'Falta')}: ${small(row.missing[language])}`
  return [
    `- ${name[language]}: \`${row?.way?.[language]}\`${instead}.`,
    row?.why[language],
    `${knownWords(known, kind)[language]}.`,
    missing,
  ]
    .filter(Boolean)
    .join(' ')
}

/** How much a whole job can save at most, in the words of the page and with every recording. */
function limitLine({ language, say }: Reader, { usual, rows }: Limit): string {
  const { figure, says, because, soon, follows } = atMost(language, usual)
  const others = rows
    .filter((row) => !row.usual)
    .map(({ name, most }) => `${small(name[language])} ${ofPrice(language, most)}`)
  const each = others.length > 0 && `${say('In other jobs', 'Em outras tarefas')}: ${others.join(', ')}.`
  return [figure, says, because, each, follows, soon].filter(Boolean).join(' ')
}

/** Which tool to use for which job today, the same rows as on its page; nothing before the benchmark has decided. */
function choices(reader: Reader): string[] {
  const { language, say, page } = reader
  const found = best()
  if (!found) return []
  const waiting = found.waiting.map(({ name }) => name).join(', ')
  const plain = found.plain.map((row) => plainLine(reader, row)).join('\n')
  return [
    `## ${say('Which is best for what, today', 'Qual é a melhor para quê, hoje')}`,
    say(
      `A tool is proven for a job only after ${found.rule.length} questions are answered with yes. ${link('The whole table and the questions', page('/best'))}.`,
      `Uma ferramenta só é comprovada para uma tarefa depois de ${found.rule.length} perguntas com sim como resposta. ${link('A tabela inteira e as perguntas', page('/best'))}.`,
    ),
    ...(found.limit ? [limitLine(reader, found.limit)] : []),
    ...(plain ? [`${JOB_KINDS.plain[language]}:`, plain, say('With a tool:', 'Com uma ferramenta:')] : []),
    found.jobs
      .map((row) => jobLine(reader, row))
      .concat(waiting ? `- ${KNOWN['not-tested'][language]}: ${waiting}.` : [])
      .concat(found.open.map((sentence) => `- ${sentence[language]}`))
      .join('\n'),
  ]
}

/** One call of our own tool: what is typed, where it would go and the change that we found. */
const callLine =
  (language: LanguageId) =>
  ({ typed, to, brief }: CallRow): string => {
    const change = brief && ` (${brief.number[language]} ${brief.of[language]})`
    return `\`${typed?.[language]}\`: ${to[language]}${change ?? ''}`
  }

/** One text that a person pastes: what is pasted, where it goes and the change that we found. */
const pastedLine =
  (language: LanguageId) =>
  ({ inside, to, brief }: PastedRow): string => {
    const change = brief && ` (${brief.number[language]} ${brief.of[language]})`
    return `${inside[language]}: ${to[language]}${change ?? ''}`
  }

/** Our own tool: what it does, what it calls today and why not the rest; nothing before the benchmark has decided. */
function ours(reader: Reader): string[] {
  const { language, say, page } = reader
  const found = select()
  if (!found) return []
  const { counts, on, asks, waits, off, pasted } = found
  const rows: Record<Said, CallRow[]> = { on, asks, waits }
  const because: Record<Said, string> = {
    on: '',
    asks: say(', because the text loses something', ', porque o texto perde algo'),
    waits: say(', a test with whole jobs', ', um teste com tarefas inteiras'),
  }
  const calls = saidOf(counts).map((standing) => {
    const { what, waits: open } = lineWords(language, standing, counts[standing])
    const texts = pasted.filter((one) => one.standing === standing).map(pastedLine(language))
    const each = texts.concat(rows[standing].map(callLine(language)))
    return [
      open ? `${what}, ${open}${because[standing]}` : what,
      ...(each.length > 0 ? [each.join('; ')] : []),
    ]
      .join(': ')
      .concat('.')
  })
  const why = off.map(({ no, who, rows: own }) => {
    const many = `${int(language, own.length)} ${countWords('off', own.length)[language]}`
    return `${many}, ${small(no[language])}: ${who[language]}.`
  })
  const unpasted = pasted
    .filter(({ standing }) => standing === 'off')
    .map(({ no, inside, to }) => {
      const one = `${int(language, 1)} ${countWords('off', 1)[language]}`
      return `${one}, ${small(no[language])}: ${inside[language]} ${say('with', 'com')} ${to[language]}.`
    })
  return [
    `## ${say(`${NAME.en}, our own program, today`, `${NAME['pt-br']}, o nosso programa, hoje`)}`,
    STEPS.map((step, at) => `${at + 1}. ${step[language]}`).join('\n'),
    `${WHY[language]} ${BECAUSE[language]}`,
    [
      DOES[language],
      ELSE[language],
      whereSaid(language, REPOSITORY),
      ...(found.most === undefined ? [] : [mostWords(language, found.most)]),
      `${link(say('Each of its calls with the reason', 'Cada chamada dele com o motivo'), page(PROGRAM_PAGE))}.`,
    ].join(' '),
    calls
      .concat(why, unpasted)
      .map((text) => `- ${text}`)
      .join('\n'),
  ]
}

const OPEN_MEANING: Words = {
  en: 'Only a first part is recorded and it proves nothing yet. That is not a bad result: we decide when all pairs are in.',
  'pt-br':
    'Só a primeira parte foi gravada e ela ainda não prova nada. Isso não é um resultado ruim: decidimos quando todos os pares chegarem.',
}

const COLOURS: Words = both((language) =>
  Object.values(MEANINGS.tones)
    .map((words) => words[language])
    .join(' '),
)

const meanings = ({ language, say }: Reader): string[] => {
  const { yes, no, unproven, 'almost-none': almost, 'never-used': unused } = MEANINGS.verdicts
  const answers = evalList().map(({ id, tool }) => verdictOf(id, tool))
  const used = new Set(answers.map(({ id }) => id))
  const begun = answers.some(({ first_part: first }) => first)
  const heads = new Set(answers.map(({ word }) => word.en))
  const open = (word: string): Words | undefined => (begun && heads.has(word) ? OPEN_MEANING : undefined)
  const {
    first_part: part,
    change_pct: total,
    typical_change_pct: typical,
    typical_range_pct: range,
    facts,
    simpler_ways: simpler,
    no_verdict: silent,
    tokens,
  } = MEANINGS.fields
  const lines: [string, Words | undefined][] = [
    [say('Yes', 'Sim'), yes],
    [say('No', 'Não'), no],
    [say('Not proven', 'Não comprovado'), unproven],
    [say('Colours of the pages', 'Cores das páginas'), COLOURS],
    [say('No verdict', 'Sem veredito'), silent],
    [say('No clear saving so far', 'Sem economia clara até agora'), open('No clear saving so far')],
    [say('No clear difference so far', 'Sem diferença clara até agora'), open('No clear difference so far')],
    [say('Almost no change', 'Quase nada muda'), almost],
    [
      say('No result about the tool', 'Sem resultado sobre a ferramenta'),
      used.has('never-used') ? unused : undefined,
    ],
    [say('First part', 'Primeira parte'), begun ? part : undefined],
    [say('% less to read', '% menos para ler'), total],
    [say('Typical change', 'Mudança típica'), typical],
    [say('Range', 'Faixa'), range],
    [say('Facts kept', 'Fatos mantidos'), facts],
    [say('Simpler way', 'Jeito mais simples'), simpler],
    ['Tokens', tokens],
  ]
  return [
    `## ${say('What the words and numbers mean', 'O que as palavras e os números querem dizer')}`,
    lines.flatMap(([name, words]) => (words ? [`- ${name}: ${words[language]}`] : [])).join('\n'),
  ]
}

const ways = ({ language, say, page }: Reader): string[] => [
  `## ${say('How we test', 'Como testamos')}`,
  [
    `- ${link(say('The idea', 'A ideia'), page('/how'))}`,
    `- ${link(say('Every test and its question', 'Cada teste e a sua pergunta'), page('/how/evals'))}`,
    `- ${link(say('What keeps it fair', 'O que torna justo'), page('/how/fair'))}`,
    `- ${link(say('When a difference is real', 'Quando uma diferença é real'), page('/how/numbers'))}`,
    `- ${link(say('The proof, and how to run it again', 'A prova, e como rodar de novo'), page('/how/proof'))}`,
    `- ${link(OWN_TEST.name[language].replace(/\.$/, ''), OWN_TEST_AT)}: ${OWN_TEST.how[language]} ${OWN_TEST.same[language]}`,
  ].join('\n'),
]

/** The documents of the method. They are written in English only. */
const method = ({ say }: Reader): string[] => {
  const all = documents()
  if (all.length === 0) return []
  return [
    `## ${say('The method in full', 'O método completo, em inglês')}`,
    all.map(({ name, title, about }) => `- ${link(title, full(documentPath(name)))}: ${about}`).join('\n'),
  ]
}

const files = ({ language, say }: Reader): string[] => [
  `## ${say('The same as files', 'O mesmo em arquivos')}`,
  [
    `- ${link('index.json', full(`${DATA}/index.json`))}: ${say('every tool and test with its answer, and what each word means', 'cada ferramenta e teste com a resposta, e o que cada palavra quer dizer')}`,
    ...(best()
      ? [
          `- ${link('best.json', full(`${DATA}/best.json`))}: ${say('which tool is best for which job, and why', 'qual ferramenta é melhor para qual tarefa, e por quê')}`,
        ]
      : []),
    `- ${link('schema.json', full(`${DATA}/schema.json`))}: ${say('the form of every file, field by field', 'a forma de cada arquivo, campo por campo')}`,
    `- ${say('A test with every example', 'Um teste com cada exemplo')}: \`${full(testData('{tool}', '{test}'))}\`. ${say('Where we publish the record of its sessions, `files.record` leads to it.', 'Onde publicamos o registro das sessões, `files.record` leva a ele.')}`,
    `- ${say('A skill with every job of its test', 'Uma skill com cada tarefa do seu teste')}: \`${full(skillData('{skill}'))}\`.`,
    `- ${link('llms-full.txt', full(localize(language, '/llms-full.txt')))}: ${say('every test with every example in one text', 'cada teste com cada exemplo num texto só')}`,
    `- ${say('Every page as Markdown: its address with .md at the end, or ask for `text/markdown`', 'Cada página em Markdown: o endereço dela com .md no fim, ou peça `text/markdown`')}`,
  ].join('\n'),
]

/** The skills by their author: the tested ones with their answer, the others by name. */
function skills(reader: Reader): string[] {
  const { language, say, page } = reader
  const all = people().map(({ id, name, skills: own }) => ({
    id,
    name,
    waiting: own.flatMap((skill) => (skillTest(skill) || NO_FAIR_TEST[skill.id] ? [] : [skill.name])),
    untested: own.flatMap((skill) => (NO_FAIR_TEST[skill.id] ? [skill.name] : [])),
    tested: own.flatMap((skill) => {
      const test = skillTest(skill)
      if (!test) return []
      const { does } = toldOf(language, skill.id, skill.promise, skill.counts)
      return [
        `  - ${link(skill.name, page(`/skills/${id}/${skill.name}`))}: ${ended(does)} ${answered(language, test.answer)}`,
        ...skillFacts(reader, skill, test.result).map((line) => `    - ${line}`),
      ]
    }),
  }))
  const none = all.every(({ tested }) => tested.length === 0)
  const waits = none ? '' : say('no result yet for ', 'ainda sem resultado para ')
  return [
    `## ${none ? say('Skills: no result yet', 'Skills: ainda sem resultado') : 'Skills'}`,
    all
      .flatMap(({ id, name, waiting, untested, tested }) => {
        const author = `- ${link(name, page(`/skills/${id}`))}`
        const rest = [
          waiting.length > 0 && `${waits}${waiting.join(', ')}`,
          untested.length > 0 &&
            `${say('we know no fair test for ', 'não conhecemos um teste justo para ')}${untested.join(', ')}`,
        ].filter(Boolean)
        return [rest.length > 0 ? `${author}: ${rest.join('; ')}` : author].concat(tested)
      })
      .join('\n'),
  ]
}

/** What is being tested now, as the pages say it. Nothing is known about it, and it is in no count. */
function testedNow({ language, say, page }: Reader): string[] {
  const { tools, skills: own } = inTest()
  const state = `${capital(IN_TEST[language])}, ${NO_RESULT[language]}`
  const lines = tools.map(({ name, version, licence, url, does, asks, due }) => {
    const known = `- ${link(`${name} ${version}`, url)} (${licence}): ${does[language]} ${state}.`
    const ask = `${say('We ask', 'Perguntamos')}: ${asks[language]}`
    return [known, ask, ...(due === NO_RESULT ? [] : [`${capital(due[language])}.`])].join(' ')
  })
  const names = own.map(({ name, href }) => link(name, page(href))).join(', ')
  const rest = names ? [`- ${link('Skills', page('/skills'))}: ${names}. ${state}.`] : []
  return lines.length + rest.length > 0 ? [`## ${NOW[language]}`, lines.concat(rest).join('\n')] : []
}

const byKind = (reader: Reader): string[] =>
  kinds().flatMap(({ name, tools }) => {
    const lines = tools.flatMap((tool) => toolLines(reader, tool))
    return lines.length > 0 ? [`## ${name[reader.language]}`, lines.join('\n')] : []
  })

const joined = (parts: string[]): string => `${parts.filter(Boolean).join('\n\n')}\n`

/** The short map of the site: what is known about each tool today, what the words mean and where the rest is. */
export function llms(language: LanguageId): string {
  const reader = readerOf(language)
  return joined([
    ...opening(reader),
    ...choices(reader),
    ...ours(reader),
    ...byKind(reader),
    ...testedNow(reader),
    ...skills(reader),
    ...meanings(reader),
    ...ways(reader),
    ...method(reader),
    ...files(reader),
  ])
}

/** Every example of a test in a table under its name; nothing for a test without examples to show. */
function examplesOf(reader: Reader, tool: string, test: string): string[] {
  const table = examplesTable(reader, tool, test)
  const name = evalOf(test, tool)?.name[reader.language] ?? test
  return table ? [`### ${toolLine(tool)?.line.name ?? tool}: ${name}`, table] : []
}

/** How many of the facts of the whole text the side with the tool still shows. */
const keptOf = ({ of }: Reader, facts: { kept: number; of: number } | Absent) =>
  isAbsent(facts) ? undefined : of(facts.kept, facts.of)

/** What to type with the tool and what it replaces. */
const commandsOf = ({ say }: Reader, commands: { without: string; with: string } | Absent) =>
  isAbsent(commands)
    ? undefined
    : `${quoted(commands.with)} ${say('in place of', 'no lugar de')} ${quoted(commands.without)}`

/** Each promise with the words of the project, where it says so, and what broke it. */
const promiseLines = (reader: Reader, { promises, examples }: TestFile): string[] =>
  promises?.each.map((one) => {
    const { say } = reader
    const names = one.broken_in.map((id) => quoted(examples.find((example) => example.id === id)?.name ?? id))
    const by = names.length > 0 ? ` ${say('Broken by', 'Quebrada por')}: ${names.join(', ')}.` : ''
    return `  - ${heldLine(reader, one)} ${say('The project says', 'O projeto diz')}: “${one.says}” (${one.source}).${by}`
  }) ?? []

/** One test in full words: the question, how it ran, what came out, what stays open and how to run it again. */
function testText(reader: Reader, tool: string, test: string): string[] {
  const { language, say, page } = reader
  const file = testFile(tool, test)
  if (!file) return []
  const { answer, version, results } = file
  const [main] = results
  const score = briefScoreOf(test, tool)
  const [measure] = main?.measures ?? []
  const plain = file.sides.find(({ role }) => role === 'without')?.id
  const other = file.sides.find(({ id }) => id === main?.against && id !== plain)?.name[language]
  const against = other ? `, ${say('against', 'contra')} “${other}”` : ''
  const change = measure && !isAbsent(measure.change_pct) ? percent(language, measure.change_pct) : undefined
  const typical =
    measure && !isAbsent(measure.typical_change_pct)
      ? percent(language, measure.typical_change_pct)
      : undefined
  const range = measure && Array.isArray(measure.typical_range_pct) ? measure.typical_range_pct : undefined
  const lines: [string, string | undefined][] = [
    [say('Question', 'Pergunta'), file.question[language]],
    [say('How', 'Como'), file.how[language]],
    [say('Answer', 'Resposta'), answered(language, answer) + beside(language, answer)],
    [say('What went wrong', 'O que deu errado'), file.went_wrong?.sentence[language]],
    [
      `${say('All examples added up', 'Todos os exemplos somados')}, ${MEASURES[measure?.measure ?? '']?.name[language].toLowerCase() ?? measure?.measure}${against}`,
      change,
    ],
    [say('Facts kept', 'Fatos mantidos'), main && keptOf(reader, main.facts)],
    [
      `${say('Typical change', 'Mudança típica')}${against}`,
      typical &&
        (range
          ? `${typical} (${say('between', 'entre')} ${range.map((end) => percent(language, end)).join(` ${say('and', 'e')} `)})`
          : typical),
    ],
    [
      say('Examples', 'Exemplos'),
      say(
        `${int(language, file.examples_count)}, of them ${int(language, file.independent_examples)} independent`,
        `${int(language, file.examples_count)}, dos quais ${int(language, file.independent_examples)} independentes`,
      ),
    ],
    [
      say('Version', 'Versão'),
      `${told(language, version.tested)} (${say('newest', 'a mais nova')}: ${told(language, version.newest)})`,
    ],
    [say('Date', 'Data'), told(language, file.date)],
    [say('For example', 'Por exemplo'), commandsOf(reader, file.commands)],
    [say('What stays open', 'O que fica em aberto'), file.stays_open[language]],
    [say('Run it again', 'Rodar de novo'), `\`${file.repeat.command}\``],
    [say('Page', 'Página'), page(pageOfTest(tool, test))],
    [say('File', 'Arquivo'), full(testData(tool, test))],
  ]
  return [
    `#### ${file.name[language]}`,
    lines
      .flatMap(([name, text]) => (text ? [`- ${name}: ${text}`] : []))
      .concat(
        usedLines(reader, file.use_of_the_tool)
          .concat(simplerLines(reader, file.simpler_ways))
          .map((line) => `- ${line}`),
      )
      .concat((score ? jobLines(reader, score, true) : []).map((line) => `- ${line}`))
      .concat(
        file.promises
          ? `- ${say('Promises of the project', 'Promessas do projeto')}: ${file.promises.sentence[language]}`
          : [],
        promiseLines(reader, file),
      )
      .join('\n'),
  ]
}

/** The measures without a number, the ones with the same reason together. */
function gapsOf(language: LanguageId, gaps: { name: Words; why: Words }[]): string[] {
  const reasons = [...new Set(gaps.map(({ why }) => why[language]))]
  return reasons.map((reason) => {
    const all = gaps.filter(({ why }) => why[language] === reason).map(({ name }) => name[language])
    return `  - ${all.join(', ')}: ${reason}`
  })
}

function toolText(reader: Reader, { id, suite }: { id: string; suite: string }): string[] {
  const { language, say, page } = reader
  const file = toolFile(id)
  if (!file) return []
  const missing = gapsOf(language, file.not_measured)
  return [
    `### ${file.name}`,
    [
      `- ${say('What it does', 'O que faz')}: ${ended(file.does[language])}`,
      `- ${say('Answer', 'Resposta')}: ${answered(language, file.answer)}`,
      ...(missing.length > 0 ? [`- ${say('Not measured yet', 'Ainda não medido')}:`, ...missing] : []),
      `- ${say('Page', 'Página')}: ${page(pageOfTool(id, suite))}`,
    ].join('\n'),
    ...file.tests.flatMap((test) => testText(reader, id, test.id)),
  ]
}

/** Everything in one text: the map, each test in full words, and every example at the end. */
export function llmsFull(language: LanguageId): string {
  const reader = readerOf(language)
  const { say } = reader
  return joined([
    ...opening(reader),
    ...choices(reader),
    ...ours(reader),
    ...kinds().flatMap(({ name, tools }) =>
      [`## ${name[language]}`].concat(tools.flatMap((tool) => toolText(reader, tool))),
    ),
    ...testedNow(reader),
    ...skills(reader),
    ...meanings(reader),
    ...ways(reader),
    ...method(reader),
    ...files(reader),
    `## ${say('Every example', 'Cada exemplo')}`,
    say(
      'Text to read in tokens; for the linters, the time or the memory that the test measures first; for whole jobs, the measures of the page. A change below zero is less.',
      'Texto para ler em tokens; nos linters, o tempo ou a memória que o teste mede primeiro; nas tarefas inteiras, as medidas da página. Uma mudança abaixo de zero é menos.',
    ),
    ...evalList().flatMap(({ id, tool }) => examplesOf(reader, tool, id)),
  ])
}
