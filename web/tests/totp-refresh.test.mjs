import test from 'node:test'
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { runInNewContext } from 'node:vm'
import { setImmediate as flush } from 'node:timers/promises'
import { compileScript, parse } from 'vue/compiler-sfc'
import * as vue from 'vue'
import ts from 'typescript'

// Exercise the page's actual Vue lifecycle with a controllable clock and HTTP responses.
const file = new URL('../src/views/totp/index.vue', import.meta.url)
const script = compileScript(parse(readFileSync(file, 'utf8')).descriptor, { id: 'totp' })
const { outputText } = ts.transpileModule(script.content, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
})
const renderer = vue.createRenderer({ createComment: () => ({}), insert() {}, remove() {} })
const rows = (...seconds) => seconds.map((remaining, id) => ({ id, remaining, period: 30 }))

function mount(t) {
  t.mock.timers.enable({ apis: ['setInterval', 'setTimeout', 'Date'] })
  const calls = []
  const api = {
    getTotpListApi(signal) {
      return new Promise((resolve, reject) => calls.push({ signal, resolve, reject }))
    },
    async deleteTotpApi() {},
  }
  const modules = { vue, '../../api/totp': api, 'element-plus': { ElMessage: { success() {} } } }
  const document = Object.assign(new EventTarget(), { hidden: false })
  const exports = {}
  runInNewContext(outputText, {
    exports, require: name => modules[name] ?? {}, document, window: new EventTarget(),
    AbortController, setInterval, clearInterval, setTimeout, clearTimeout, Date,
  })
  let page
  const app = renderer.createApp({
    setup() {
      page = exports.default.setup({}, { expose() {} })
      return () => null
    },
  })
  app.mount({})
  let mounted = true
  function unmount() {
    if (mounted) app.unmount()
    mounted = false
  }
  t.after(unmount)
  return { page, calls, unmount, tick: ms => t.mock.timers.tick(ms), hide(hidden) {
    document.hidden = hidden
    document.dispatchEvent(new Event('visibilitychange'))
  } }
}

test('coincident expiries, slow network and mixed periods have one GET in flight', async t => {
  const { calls, tick } = mount(t)
  assert.equal(calls.length, 1)
  calls[0].resolve(rows(1, 1, 31))
  await flush()
  tick(1000)
  assert.equal(calls.length, 2)
  tick(3500)
  assert.equal(calls.length, 2)
  calls[1].resolve(rows(30, 30, 30))
  await flush()
  tick(29000)
  assert.equal(calls.length, 2)
  tick(1000)
  assert.equal(calls.length, 3)
})

test('unmount before first response cannot leave a live timer', async t => {
  const { calls, tick, unmount } = mount(t)
  unmount()
  calls[0].resolve(rows(1))
  await flush()
  tick(5000)
  assert.equal(calls.length, 1)
  assert.equal(calls[0].signal.aborted, true)
})

test('several mutations during a refresh trigger just one follow-up', async t => {
  const { page, calls, tick } = mount(t)
  calls[0].resolve(rows(1, 1))
  await flush()
  tick(1000)
  await Promise.all([page.handleDelete(0), page.handleDelete(1)])
  assert.equal(calls.length, 2)
  calls[1].resolve(rows(30, 30))
  await flush()
  assert.equal(calls.length, 3)
  calls[2].resolve([])
  await flush()
  assert.equal(page.accounts.value.length, 0)
})

test('invalid zero-duration rows do not poll every second', async t => {
  const { calls, tick } = mount(t)
  calls[0].resolve(rows(0, 30))
  await flush()
  tick(29000)
  assert.equal(calls.length, 1)
  tick(1000)
  assert.equal(calls.length, 2)
})

test('background tab catches up once on return, not on every focus', async t => {
  const { calls, tick, hide } = mount(t)
  calls[0].resolve(rows(10))
  await flush()
  hide(true)
  tick(3000)
  hide(false)
  assert.equal(calls.length, 1)
  hide(true)
  tick(30000)
  assert.equal(calls.length, 1)
  hide(false)
  hide(false)
  assert.equal(calls.length, 2)
})

test('failed refresh releases the request and backs off before retry', async t => {
  const { calls, tick } = mount(t)
  calls[0].resolve(rows(1))
  await flush()
  tick(1000)
  calls[1].reject(new Error('offline'))
  await flush()
  tick(4000)
  assert.equal(calls.length, 2)
  tick(1000)
  assert.equal(calls.length, 3)
})
