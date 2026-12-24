type Schema = Record<string, unknown>

const isObject = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value)

const kindOf = (value: unknown): string => {
  if (value === null) return 'null'
  if (Array.isArray(value)) return 'array'
  return Number.isInteger(value) ? 'integer' : typeof value
}

const fits = (type: unknown, kind: string): boolean =>
  type === kind || (type === 'number' && kind === 'integer')

/** Every place where `value` breaks the part of JSON Schema that the site itself uses. */
export function faults(value: unknown, schema: Schema, root: Schema = schema, at = ''): string[] {
  const { $ref: reference, anyOf, oneOf, type, const: only, enum: allowed } = schema
  if (typeof reference === 'string') {
    const found = isObject(root['$defs']) ? root['$defs'][reference.replace('#/$defs/', '')] : undefined
    return isObject(found) ? faults(value, found, root, at) : [`${at}: ${reference} is missing`]
  }
  const choices = anyOf ?? oneOf
  if (Array.isArray(choices)) {
    const each = choices.filter(isObject).map((choice) => faults(value, choice, root, at))
    return each.some((found) => found.length === 0)
      ? []
      : (each.toSorted((a, b) => a.length - b.length)[0] ?? [])
  }
  if ('const' in schema) return value === only ? [] : [`${at}: is not ${String(only)}`]
  if (Array.isArray(allowed)) return allowed.includes(value) ? [] : [`${at}: ${String(value)} is unknown`]
  if (type !== undefined && !fits(type, kindOf(value))) return [`${at}: is ${kindOf(value)}`]
  return isObject(value) ? fieldsOf(value, schema, root, at) : entriesOf(value, schema, root, at)
}

function entriesOf(value: unknown, { items }: Schema, root: Schema, at: string): string[] {
  if (!Array.isArray(value) || !isObject(items)) return []
  return value.flatMap((entry, index) => faults(entry, items, root, `${at}/${index}`))
}

function fieldsOf(
  value: Record<string, unknown>,
  { properties, required, additionalProperties: others }: Schema,
  root: Schema,
  at: string,
): string[] {
  const known = isObject(properties) ? properties : {}
  const missing = Array.isArray(required) ? required.filter((name) => !(String(name) in value)) : []
  return missing
    .map((name) => `${at}/${String(name)}: is missing`)
    .concat(
      Object.entries(value).flatMap(([name, entry]) => {
        const rule = known[name] ?? others
        if (rule === false) return [`${at}/${name}: is not in the schema`]
        return isObject(rule) ? faults(entry, rule, root, `${at}/${name}`) : []
      }),
    )
}
