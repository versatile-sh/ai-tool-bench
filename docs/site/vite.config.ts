import { resolve, sep } from 'node:path'
import { reactRouter } from '@react-router/dev/vite'
import { defineConfig, type Plugin } from 'vite'
import { dataRoot } from './src/root.ts'
import { suites } from './src/suites.ts'

/** Reloads the browser when a result, a case or a document of any suite changes on disk. */
function watchData(): Plugin {
  return {
    name: 'bench-watch-data',
    configureServer(server) {
      const root = dataRoot()
      const watched = suites
        .flatMap((suite) => [suite.results, suite.cases].concat(Object.values(suite.docs)))
        .map((path) => resolve(root, path))
      server.watcher.add(watched)
      server.watcher.on('all', (_event, file) => {
        if (watched.some((path) => file === path || file.startsWith(path + sep)))
          server.ws.send({ type: 'full-reload' })
      })
    },
  }
}

export default defineConfig({
  plugins: [watchData(), reactRouter()],
  build: { assetsInlineLimit: (file) => (file.endsWith('.webp') ? false : undefined) },
  server: { fs: { allow: ['../..'] } },
})
