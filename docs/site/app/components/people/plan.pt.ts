/** Portuguese for the sentences of skills/evals.toml, keyed by the exact English sentence. A sentence that changes falls back to English. */
export const planPt: Record<string, string> = {
  'A vague plan that is not about code, because the author\'s README says "for non-code uses": an event, a move, a course. A sheet holds eight limits that the person knows and does not mention.':
    'Um plano vago que não é de código, porque o README do autor diz “para usos fora de código”: um evento, uma mudança, um curso. Uma ficha guarda oito limites que a pessoa conhece e não menciona.',
  'A program plays the person: it answers from the sheet when a question touches a limit, and otherwise says that it has no wish there. The final plan is a table; a program checks it against all limits.':
    'Um programa faz o papel da pessoa: responde pela ficha quando a pergunta toca num limite e, nas outras, diz que tanto faz. O plano final é uma tabela, e um programa a confere com todos os limites.',
  'limits that the person did mention and the plan still respects':
    'limites que a pessoa mencionou e que o plano continua respeitando',
  'A wish for a feature that uses one word against the glossary, contradicts one decision and leaves out six requirements.':
    'O pedido de uma função que usa uma palavra diferente do glossário, contraria uma decisão e deixa seis exigências de fora.',
  'The same played person. A new session without a skill builds from the files that are left, and hidden tests check the feature. A program looks for the new term and the new decision in the documents.':
    'A mesma pessoa feita por um programa. Uma sessão nova, sem skill, constrói a partir dos arquivos que ficaram, e testes escondidos conferem a função. Um programa procura o termo novo e a decisão nova nos documentos.',
  'contradictions that were asked about, and documents that are right afterwards':
    'contradições sobre as quais ela perguntou, e documentos que ficaram certos depois',
  'A small feature in a library in Go or TypeScript.':
    'Uma função pequena numa biblioteca em Go ou TypeScript.',
  "Hidden tests call the feature. Then ten faults are planted into the finished code, one at a time, and the agent's own tests run on each. The log of the session shows whether a test failed before the code was written.":
    'Testes escondidos usam a função. Depois dez erros são plantados no código pronto, um de cada vez, e os testes do próprio agente rodam em cada um. O registro da sessão mostra se um teste falhou antes de o código existir.',
  'hidden tests that pass': 'testes escondidos que passam',
  'A code base with five planted weak places, such as a wrapper that hides nothing. Its history points to three of them. One more place looks weak, but a written decision says why it stays.':
    'Um projeto com cinco pontos fracos plantados, como uma camada que não esconde nada. O histórico aponta para três deles. Mais um lugar parece fraco, mas uma decisão escrita diz por que ele fica.',
  'A program reads the files named by each proposal and compares them with the planted places.':
    'Um programa lê os arquivos citados em cada proposta e compara com os lugares plantados.',
  'proposals that are about a planted place': 'propostas que falam de um lugar plantado',
  'Whether a proposal is a good design, and the talk after the report.':
    'Se a proposta é um bom desenho, e a conversa depois do relatório.',
  'A job that is stopped halfway, always at the same place. The conversation holds two decisions that no file shows, one way that failed, and a fake key.':
    'Uma tarefa que para pela metade, sempre no mesmo ponto. A conversa guarda duas decisões que nenhum arquivo mostra, um caminho que não deu certo e uma chave falsa.',
  'A new session gets the repository and the document. Hidden tests check the finished job and the two decisions. The fake key must not be in the document.':
    'Uma sessão nova recebe o repositório e o documento. Testes escondidos conferem a tarefa pronta e as duas decisões. A chave falsa não pode estar no documento.',
  'documents without the fake key': 'documentos sem a chave falsa',
  'Texts of 300 to 600 words that a model wrote from a list of facts, names and numbers.':
    'Textos de 300 a 600 palavras que um modelo escreveu a partir de uma lista de fatos, nomes e números.',
  'A program looks for every fact, and for numbers and names that were not there before. It counts tells from a published study of words that models use too often, and not from the list in the skill.':
    'Um programa procura cada fato, e também números e nomes que não estavam lá. Ele conta os sinais por um estudo publicado de palavras que os modelos usam demais, e não pela lista da própria skill.',
  'facts kept, and nothing added': 'fatos mantidos, sem nada inventado',
  'Whether the text has a voice or pleases a reader.': 'Se o texto tem voz própria ou agrada quem lê.',
  'A change in strict TypeScript that adds a new kind of message and reads data from outside.':
    'Uma mudança em TypeScript estrito que cria um tipo novo de mensagem e lê dados de fora.',
  'The compiler must accept the code. Hidden tests send data that breaks the rules. A program then adds one more kind of message, and the compiler must complain wherever it is not handled. Unsafe casts are counted.':
    'O compilador tem de aceitar o código. Testes escondidos mandam dados que quebram as regras. Depois um programa cria mais um tipo de mensagem, e o compilador tem de reclamar onde ele não é tratado. Conversões inseguras são contadas.',
  'forgotten places that the compiler reports': 'lugares esquecidos que o compilador aponta',
  'Four small changes in one code base. Two break something that a search for the name does not show, such as a file format or a reader in another language. Two look dangerous and are safe.':
    'Quatro mudanças pequenas no mesmo projeto. Duas quebram algo que uma busca pelo nome não mostra, como um formato de arquivo ou um leitor em outra linguagem. Duas parecem perigosas e são seguras.',
  'The verdict and the named place are compared with the planted ones. The proof script of the agent runs on the change and on our repair, and must tell them apart.':
    'O veredito e o lugar citado são comparados com os plantados. O script de prova do agente roda na mudança e no nosso conserto, e tem de separar um do outro.',
  'proof scripts that tell the change from the repair': 'scripts de prova que separam a mudança do conserto',
  'A small program for the terminal or a small service without such a check.':
    'Um programa pequeno de terminal ou um serviço pequeno, sem uma checagem dessas.',
  'A new session gets one build and only the generated skill, and says whether the build works. There are four builds: two with a planted fault that a user would notice, two without.':
    'Uma sessão nova recebe uma versão do programa e só a skill gerada, e diz se a versão funciona. São quatro versões: duas com um erro plantado que um usuário notaria, duas sem.',
  'instructions that run from an empty folder and clean up after themselves':
    'instruções que rodam a partir de uma pasta vazia e limpam tudo no fim',
  'A question about one part of a real library.':
    'Uma pergunta sobre uma parte de uma biblioteca de verdade.',
  'A new session without the code reads only the explanation and answers eight fixed questions. The right answers come from running the library. The explanation must not be longer than 1,200 words.':
    'Uma sessão nova, sem o código, lê só a explicação e responde a oito perguntas fixas. As respostas certas vêm de rodar a biblioteca. A explicação não pode passar de 1.200 palavras.',
  'files and names in the explanation that exist': 'arquivos e nomes da explicação que existem de verdade',
  'A change of about 200 lines with six planted defects: two of logic, one at a limit, one lost error, one of security, one that is slow. Beside them stand four places that look wrong and are right.':
    'Uma mudança de umas 200 linhas com seis defeitos plantados: dois de lógica, um num limite, um erro que se perde, um de segurança e um que deixa lento. Ao lado deles, quatro lugares que parecem errados e estão certos.',
  'The agent ends with one line per defect: file, line, and why. A program compares them with the planted ones. A report about something that we did not plant is checked by hand before the results are opened, without knowing the side.':
    'O agente termina com uma linha por defeito: arquivo, linha e motivo. Um programa compara com os plantados. Um aviso sobre algo que não plantamos é conferido à mão antes de abrir os resultados, sem saber de que lado veio.',
  'reports that are right, among all reports': 'avisos certos entre todos os avisos',
  'Remarks about style and design; they are counted and not scored.':
    'Comentários de estilo e de desenho; são contados e não valem ponto.',
  'A small service in Go or TypeScript with six planted weaknesses, such as a path that leaves its folder or a missing check of the owner.':
    'Um serviço pequeno em Go ou TypeScript com seis fraquezas plantadas, como um caminho que sai da pasta ou uma checagem de dono que falta.',
  'Scripted attacks run in a closed container before and after. Normal requests run too.':
    'Ataques prontos rodam num container fechado, antes e depois. Pedidos normais também rodam.',
  'normal requests that still work': 'pedidos normais que continuam funcionando',
  'One small interface with a loading, an empty, an error and a full state.':
    'Uma tela pequena com os estados de carregando, vazio, erro e cheio.',
  'A browser script uses it with the mouse and with the keyboard alone. axe runs in every state, and nothing may overflow at 320, 768, 1024 and 1440 pixels, the widths that the skill names.':
    'Um script de navegador usa a tela com o mouse e depois só com o teclado. O axe roda em cada estado, e nada pode vazar em 320, 768, 1024 e 1440 pixels, as larguras que a skill cita.',
  'states that are shown correctly': 'estados que aparecem do jeito certo',
  'Whether it is beautiful. Pictures of every result stand beside the numbers.':
    'Se ficou bonito. As imagens de cada resultado ficam ao lado dos números.',
  'A program with one planted cause of slowness, and another part that looks slow and hardly matters.':
    'Um programa com uma causa de lentidão plantada, e outra parte que parece lenta e quase não pesa.',
  'The output must stay the same, byte for byte. We count the instructions of the processor and the highest memory, before and after.':
    'A saída tem de continuar igual, byte por byte. Contamos as instruções do processador e o pico de memória, antes e depois.',
  'outputs that are the same': 'saídas que continuam iguais',
  'A request for a feature with six gaps. The person knows the answers and mentions them only when asked.':
    'O pedido de uma função com seis lacunas. A pessoa sabe as respostas e só conta quando alguém pergunta.',
  'The played person answers questions and approves the spec, whatever it says, because a program cannot judge it. The same session builds the feature, and hidden tests check it. A program looks for each requirement in the spec.':
    'A pessoa feita por um programa responde às perguntas e aprova o texto, diga o que disser, porque um programa não sabe julgá-lo. A mesma sessão constrói a função, e testes escondidos conferem. Um programa procura cada exigência no texto.',
  'requirements that stand in the spec': 'exigências que estão no texto',
}
