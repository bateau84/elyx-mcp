import {expect, test} from 'bun:test'
import {compose} from './compose.mjs'

// Exercise the exact function serialized for Code Mode with controlled peer replies.
function fixture() {
  const refs = ['bar', 'secondary'].map(symbol => ({
    document: 'progress.md', relation: 'illustrated_by', path: 'screen.elyx', symbol
  }))
  const definition = {file: 'progress.js', symbol_name: 'drawProgress', line: 1}
  const index = {index_status: 'fresh', incomplete: false, definitions: [definition]}
  const trees = {}
  for (const {symbol} of refs) {
    trees[symbol] = {
      target: {filePath: '/project/screen.elyx', sourceRef: symbol, overridePath: ''},
      instanceOf: {file: '/project/controls.elyx', symbol: 'progress'},
      meta: {code: 'progress.js#drawProgress'},
      resolvedSize: {height: symbol === 'bar' ? 5 : 7},
      style: {fills: [{color: {token: '/project/controls.elyx#colors.accent', value: 'rgb(96 66 205 / 1)'}}]}
    }
  }
  const calls = []
  const tools = {
    okf: {external_references: async () => JSON.stringify({references: refs})},
    elyx: {design_tree: async ({ref}) => ({tree: trees[ref], contexts: {}})},
    intel: {symbol_definition: async args => {
      calls.push(args)
      return index
    }}
  }
  return {refs, trees, index, definition, calls, tools}
}

test('one lookup preserves both uses and a valid zero-based first row', async () => {
  const f = fixture()
  f.definition.line = 0
  const result = await compose('/project', f.tools)
  expect(result.branches.map(b => [b.design.height, b.definition.row])).toEqual([[5, 0], [7, 0]])
  expect(f.calls).toEqual([{project_root: '/project', file: 'progress.js', symbol: 'drawProgress'}])
})

for (const [name, change, reason] of [
  ['empty references', f => f.refs.length = 0, 'missing illustration'],
  ['one missing use', f => f.refs.pop(), 'missing illustration'],
  ['duplicate use', f => f.refs[1].symbol = 'bar', 'missing illustration'],
  ['wrong document', f => f.refs[0].document = 'other.md', 'invalid illustration'],
  ['missing symbol', f => delete f.refs[0].symbol, 'invalid illustration'],
  ['wrong occurrence', f => f.trees.secondary.target.sourceRef = 'bar', 'unresolved occurrence'],
  ['unexpected descendant', f => f.trees.bar.target.overridePath = '/C.track', 'unresolved occurrence'],
  ['missing metadata', f => delete f.trees.secondary.meta, 'invalid code address'],
  ['ambiguous address', f => f.trees.bar.meta.code += '#other', 'invalid code address'],
  ['missing token', f => delete f.trees.secondary.style.fills[0].color.token, 'missing token binding'],
  ['stale index', f => f.index.index_status = 'stale', 'incomplete index'],
  ['partial index', f => f.index.incomplete = true, 'incomplete index'],
  ['missing definition', f => f.index.definitions = [], 'missing or ambiguous definition'],
  ['wrong file', f => f.definition.file = 'other.js', 'missing or ambiguous definition'],
  ['wrong symbol', f => f.definition.symbol_name = 'other', 'missing or ambiguous definition'],
  ['duplicate definition', f => f.index.definitions.push({...f.definition, line: 9}), 'missing or ambiguous definition'],
  ['missing row', f => delete f.definition.line, 'invalid definition row'],
  ['peer failure', f => f.tools.intel.symbol_definition = async () => {throw Error('peer unavailable')}, 'peer unavailable']
]) {
  test(name + ' rejects the entire join', async () => {
    const f = fixture()
    change(f)
    await expect(compose('/project', f.tools)).rejects.toThrow(reason)
    if (['missing metadata', 'unexpected descendant', 'missing token', 'wrong occurrence', 'ambiguous address'].includes(name)) {
      expect(f.calls).toHaveLength(0)
    }
  })
}
