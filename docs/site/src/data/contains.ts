type Node = { next: Map<string, number>; fail: number; output: number[] }

/** Whether the occurrence of a needle that ends at `end` counts. */
export type Accepts = (needle: number, end: number) => boolean

/** Which of the needles occur anywhere in the text, in one pass over the text whatever their number. */
export function present(needles: string[], text: string): Set<string> {
  return new Set([...occurring(needles, text)].map((index) => needles[index]!))
}

/** The places in the list of the needles that occur in the text, counting only what `accepts` lets through. */
export function occurring(needles: string[], text: string, accepts?: Accepts): Set<number> {
  const nodes: Node[] = [{ next: new Map(), fail: 0, output: [] }]
  needles.forEach((needle, index) => {
    let at = 0
    for (let position = 0; position < needle.length; position++) {
      const letter = needle[position]!
      let to = nodes[at]!.next.get(letter)
      if (to === undefined) {
        to = nodes.push({ next: new Map(), fail: 0, output: [] }) - 1
        nodes[at]!.next.set(letter, to)
      }
      at = to
    }
    nodes[at]!.output.push(index)
  })
  const queue = [...nodes[0]!.next.values()]
  for (let head = 0; head < queue.length; head++) {
    const current = nodes[queue[head]!]!
    for (const [letter, child] of current.next) {
      let fail = current.fail
      while (fail !== 0 && !nodes[fail]!.next.has(letter)) fail = nodes[fail]!.fail
      const target = nodes[fail]!.next.get(letter)
      nodes[child]!.fail = target === undefined || target === child ? 0 : target
      nodes[child]!.output = nodes[child]!.output.concat(nodes[nodes[child]!.fail]!.output)
      queue.push(child)
    }
  }
  const found = new Set<number>()
  const seen = new Set<number>()
  let at = 0
  for (let position = 0; position < text.length; position++) {
    const letter = text[position]!
    while (at !== 0 && !nodes[at]!.next.has(letter)) at = nodes[at]!.fail
    at = nodes[at]!.next.get(letter) ?? 0
    if (!accepts) {
      if (seen.has(at)) continue
      seen.add(at)
    }
    for (const index of nodes[at]!.output)
      if (!found.has(index) && (!accepts || accepts(index, position + 1))) found.add(index)
  }
  return found
}
