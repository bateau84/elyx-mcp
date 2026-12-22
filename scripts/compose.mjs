// OpenCode executes this function's serialized source. Keep dependencies local.
export async function compose(root, tools) {
  const decode = x => typeof x === 'string' ? JSON.parse(x) : x
  const rel = file => file.startsWith(root + '/') ? file.slice(root.length + 1) : file
  const document = 'progress.md'
  const refs = decode(await tools.okf.external_references({expected_root: root, document}))
  const targets = refs.references.filter(r => r.relation === 'illustrated_by')
  if (targets.some(r => r.document !== document || !r.path || !r.symbol)) {
    throw Error('invalid illustration')
  }
  // This probe expects both documented uses. Never report a partial pair as success.
  const expected = new Set(['screen.elyx#bar', 'screen.elyx#secondary'])
  if (targets.length !== expected.size || targets.some(r => !expected.delete(r.path + '#' + r.symbol))) {
    throw Error('missing illustration or unexpected target')
  }

  // Finish design inspection before starting any code lookup. A broken second
  // branch must not send the first branch's metadata to code-intel.
  const trees = await Promise.all(targets.map(ref => tools.elyx.design_tree({
    path: ref.path, ref: ref.symbol, fields: ['instanceOf', 'meta', 'resolvedSize', 'style']
  })))
  const designs = targets.map((ref, i) => {
    const {tree, contexts} = decode(trees[i])
    const target = tree?.target
    if (!target?.filePath || rel(target.filePath) !== ref.path ||
        target.sourceRef !== ref.symbol || target.overridePath !== '') {
      throw Error('unresolved occurrence')
    }
    const fill = tree.style?.fills?.[0]?.color
    if (!fill?.token || !fill.value) throw Error('missing token binding')
    const code = tree.meta?.code
    const parts = typeof code === 'string' ? code.split('#') : []
    if (parts.length !== 2 || parts.some(part => !part.trim())) throw Error('invalid code address')
    return {
      occurrence: ref.path + '#' + ref.symbol, override: target.overridePath,
      component: rel(tree.instanceOf.file) + '#' + tree.instanceOf.symbol,
      contexts, height: tree.resolvedSize.height, token: rel(fill.token), value: fill.value, code
    }
  })

  const definitions = new Map()
  const branches = await Promise.all(designs.map(async design => {
    const code = design.code
    const [file, symbol] = code.split('#')
    if (!definitions.has(code)) {
      definitions.set(code, tools.intel.symbol_definition({project_root: root, file, symbol}))
    }
    const result = decode(await definitions.get(code))
    if (result.index_status !== 'fresh' || result.incomplete) throw Error('incomplete index')
    const hits = result.definitions.filter(d => (d.file === file || d.file === root + '/' + file) && d.symbol_name === symbol)
    if (hits.length !== 1) throw Error('missing or ambiguous definition')
    const row = hits[0].line
    if (!Number.isSafeInteger(row) || row < 0) throw Error('invalid definition row')
    return {design, definition: {file, symbol, row}}
  }))
  return {document, branches}
}
