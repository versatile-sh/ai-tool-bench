import type { Words } from '../../../src/data/status.ts'

const words = (en: string, pt: string): Words => ({ en, 'pt-br': pt })

/** Names of at most four words for the tests whose own name is longer. */
const SHORT: Record<string, Words> = {
  'agent-sessions': words('Whole jobs', 'Tarefas inteiras'),
  'rtk-commands': words('Everyday commands', 'Comandos do cotidiano'),
  'rtk-scale': words('As the repository grows', 'Repositórios cada vez maiores'),
  'rtk-test-output': words('Failing test reports', 'Testes que falham'),
  'toon-json': words('Data as text', 'Dados como texto'),
  'work-html-to-markdown': words('A pasted page', 'Uma página colada'),
  'work-yek-repo': words('A folder as text', 'Pasta num texto só'),
  'yek-packer': words('A whole folder', 'Uma pasta inteira'),
  'work-difftastic-repo': words('Review of a change', 'Revisão de uma mudança'),
  'work-ast-grep-repo': words('Questions in a repository', 'Perguntas num repositório'),
  'ast-grep-outline': words('Outline before opening', 'Esboço antes de abrir'),
  'work-esbuild-repo': words('Jobs in a repository', 'Tarefas num repositório'),
  'graphify-sessions': words('Questions about large code', 'Perguntas, código grande'),
  'agent-rewrite-comby': words('Change in many places', 'Mudança em muitos lugares'),
  'agent-comby-again': words('Many places, new projects', 'Muitos lugares, projetos novos'),
  'agent-rewrite-codemod': words('Change in many places', 'Mudança em muitos lugares'),
  'short-replies-services': words('Finishing a small service', 'Terminar um serviço'),
  holes: words('Closing holes', 'Fechar falhas'),
  'memory-found': words('Claude had found it', 'O Claude já sabia'),
  'vxc-findings': words('Findings, one by one', 'Avisos, um a um'),
  'vxc-lint-edit': words('Again, after one edit', 'Depois de uma edição'),
  'vxc-lint-rerun': words('Again, nothing changed', 'Sem mudar nada'),
  'vxc-lint-cold': words('First check', 'Primeira checagem'),
}

/** The name of a test where there is room for one line of it. */
export const shortName = ({ id, name }: { id: string; name: Words }): Words => SHORT[id] ?? name
