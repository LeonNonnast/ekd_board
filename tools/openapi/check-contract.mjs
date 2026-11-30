// Product invariants beyond the standard OpenAPI validation rules.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { load } from 'js-yaml'

const spec = load(readFileSync(new URL('../../api/openapi.yaml', import.meta.url), 'utf8'))
const resolve = value => value.$ref ? resolve(value.$ref.split('/').slice(1).reduce((o, k) => o[k], spec)) : value
let count = 0
for (const [path, item] of Object.entries(spec.paths)) {
  assert(path.startsWith('/v1/'), path)
  for (const [method, op] of Object.entries(item)) {
    count++
    const parameters = [...(item.parameters ?? []), ...(op.parameters ?? [])].map(resolve)
    for (const p of parameters) {
      if (p.in === 'query' || p.in === 'path') {
        assert(!/key|token|credential|secret|auth/i.test(p.name), `Credential parameter: ${path} ${p.name}`)
        assert(!JSON.stringify(p.schema).includes('apiKey'), `Credential schema: ${path}`)
      }
    }
    assert.deepEqual(op.security, path === '/v1/auth/login' ? [] : [{ sessionCookie: [] }])
    if (['post', 'put', 'patch', 'delete'].includes(method)) {
      assert(parameters.some(p => p.in === 'header' && p.name === 'X-CSRF-Protection' && p.required))
    }
    assert(op.responses['501'] && op.responses.default, path)
    for (const response of Object.values(op.responses).map(resolve)) {
      const cache = resolve(response.headers['Cache-Control'])
      assert.deepEqual(cache.schema.enum, ['no-store'], path)
      assert(cache.required, path)
    }
  }
}
assert.equal(count, 21, 'Update the route inventory deliberately when extending V1.')
assert.deepEqual(spec.components.schemas.Quality.enum, ['complete', 'partial', 'unavailable', 'invalid'])
const errors = spec.components.schemas.ErrorCode.enum
const states = readFileSync(new URL('../../docs/trd/004-ux.md', import.meta.url), 'utf8')
const mapped = [...states.matchAll(/^\| `([a-z_]+)` \|/gm)].map(m => m[1])
assert.deepEqual([...errors].sort(), mapped.sort(), 'Error codes must match TRD-004 §8 exactly.')
console.log(`Contract invariants passed (${count} operations; no URL credentials, private no-store, security, CSRF, state codes).`)
