import { renderToReadableStream } from 'react-dom/server'
import { ServerRouter, type EntryContext } from 'react-router'

/** For the server in front of the pages, so that the process reads and watches the data once. */
export { dataVersion } from '../src/data/store.server.ts'
export { datasetOf } from '../src/machine/dataset.server.ts'

export const streamTimeout = 5000

export default async function handleRequest(
  request: Request,
  status: number,
  headers: Headers,
  context: EntryContext,
) {
  let code = status
  const stream = await renderToReadableStream(<ServerRouter context={context} url={request.url} />, {
    signal: AbortSignal.timeout(streamTimeout),
    onError(error) {
      code = 500
      console.error(error)
    },
  })
  await stream.allReady
  headers.set('content-type', 'text/html; charset=utf-8')
  return new Response(stream, { status: code, headers })
}
