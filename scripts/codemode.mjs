// Bun-only lab. The local provider supplies one deterministic execute call.
// No model account, user OpenCode configuration or global MCP registration.
import assert from 'node:assert/strict'
import {execFileSync} from 'node:child_process'
import {mkdtempSync, mkdirSync, rmSync, writeFileSync} from 'node:fs'
import {tmpdir} from 'node:os'
import {join, resolve} from 'node:path'

await run()

// This function is sent as source to OpenCode. Only catalog tools run inside it.
async function compose(root) {
  const decode = x => typeof x==='string' ? JSON.parse(x) : x
  const refs = decode(await tools.okf.external_references({expected_root:root,document:'progress.md'}))
  const targets = refs.references.filter(r=>r.relation==='illustrated_by')
  const definitions = new Map()
  const branches = await Promise.all(targets.map(async ref=>{
    const {tree,contexts}=decode(await tools.elyx.design_tree({path:ref.path,ref:ref.symbol,
      fields:['instanceOf','meta','resolvedSize','style']}))
    const rel=file=>file.startsWith(root+'/')?file.slice(root.length+1):file
    const fill=tree.style.fills[0].color
    const design={occurrence:rel(tree.target.filePath)+'#'+tree.target.sourceRef,
      override:tree.target.overridePath,component:rel(tree.instanceOf.file)+'#'+tree.instanceOf.symbol,
      contexts,height:tree.resolvedSize.height,token:rel(fill.token),value:fill.value,code:tree.meta?.code}
    if (design.occurrence!==ref.path+'#'+ref.symbol || !design.code) throw Error('unresolved occurrence')
    const [file,symbol] = design.code.split('#')
    if (!definitions.has(design.code)) {
      definitions.set(design.code,tools.intel.symbol_definition({project_root:root,file,symbol}))
    }
    const result=decode(await definitions.get(design.code))
    if(result.index_status!=='fresh'||result.incomplete) throw Error('incomplete index')
    const hits=result.definitions.filter(d=>(d.file===file||d.file===root+'/'+file)&&d.symbol_name===symbol)
    if(hits.length!==1) throw Error('missing or ambiguous definition')
    return {design,definition:{file,symbol,row:hits[0].line}}
  }))
  return {document:'progress.md',branches}
}

async function run() {
  const binary=(key,name)=>{
    const path=Bun.which(process.env[key]||name)
    if(!path) throw Error('Set '+key+' to the absolute path of '+name)
    return resolve(path)
  }
  const cli=binary('ELYX_BIN','elyx'), oc=binary('OPENCODE_BIN','opencode')
  const okf=binary('OKF_MCP_BIN','okf-mcp'), intel=binary('CODE_INTEL_MCP_BIN','code-intel-mcp')
  const dir=mkdtempSync(join(tmpdir(),'elyx-mode-'))
  const root=join(dir,'project'),home=join(dir,'home')
  let provider
  try {
    mkdirSync(root)
    mkdirSync(home)
    const write=(file,data)=>writeFileSync(join(root,file),data)
    execFileSync(cli,['--create','.'],{cwd:root})
    write('package.json','{"private":true,"type":"module"}')
    write('progress.md',`---
type: Architecture
title: Evaluation progress
description: Progress in the main view and dialog
tags: [evaluation]
external_refs:
  - relation: illustrated_by
    path: screen.elyx
    symbol: bar
  - relation: illustrated_by
    path: screen.elyx
    symbol: secondary
---
The main indicator is compact. The dialog retains the shared height.
`)
    write('progress.js','// @elyx controls.elyx#progress\nexport function drawProgress(bar, done) { bar.value = done }\n')
    write('controls.elyx',`export colors = tokens { accent: #6042CD }
export progress = frame { width: 300px, height: 7px, fill: colors.accent,
 meta: { code: "progress.js#drawProgress" } }
`)
    write('screen.elyx',`import "controls.elyx" as Controls
main = frame { width: 320px, height: 40px, children: [bar] }
bar = frame : Controls.progress { height: 5px, left: 10px, top: 10px }
modal = frame { width: 320px, height: 40px, top: 60px, children: [secondary] }
secondary = frame : Controls.progress { left: 10px, top: 10px }
`)
    execFileSync(cli,['diagnostics','screen.elyx'],{cwd:root})
    const code='return await ('+compose.toString()+')('+JSON.stringify(root)+')'
    let sent=0, returned
    provider=Bun.serve({hostname:'127.0.0.1',port:0,async fetch(req){
      const q=await req.json(), last=q.messages.at(-1)
      const call=q.tools?.some(t=>t.function?.name==='execute')&&last.role==='user'&&!sent
      if(call) sent++
      if(last.role==='tool') returned=last.content
      const delta=call?{role:'assistant',tool_calls:[{index:0,id:'call_123',type:'function',
        function:{name:'execute',arguments:JSON.stringify({code})}}]}:{role:'assistant',content:'Done'}
      const chunk=(delta,finish_reason)=>'data: '+JSON.stringify({id:'chatcmpl-test',object:'chat.completion.chunk',
        created:123,model:'test',choices:[{index:0,delta,finish_reason}]})+'\n\n'
      return new Response(chunk(delta,null)+chunk({},call?'tool_calls':'stop')+'data: [DONE]\n\n',
        {headers:{'Content-Type':'text/event-stream'}})
    }})
    const local=(...command)=>({type:'local',command})
    write('opencode.json',JSON.stringify({providers:{probe:{env:['PROBE_KEY'],
      package:'@opencode/ai/providers/openai-compatible',settings:{baseURL:provider.url.origin+'/v1'},
      models:{test:{name:'test',limit:{context:64000,output:6000}}}}},
      mcp:{servers:{okf:local(okf),intel:local(intel),elyx:local(binary('ELYX_MCP_BIN','elyx-mcp'),'-elyx',cli)}}}))
    const child=Bun.spawn([oc,'run','--standalone','-m','probe/test','--format','json','--title','Elyx lab','Trace progress'],
      {cwd:root,env:{PATH:process.env.PATH,HOME:home,PROBE_KEY:'local',OPENCODE_DISABLE_AUTOUPDATE:'1',
        OPENCODE_DISABLE_MODELS_FETCH:'1'},stdout:'pipe',stderr:'inherit',timeout:45000})
    const output=await new Response(child.stdout).text()
    const status=await child.exited
    assert.ok(status===0&&sent===1&&returned,output.slice(-1800))
    let tree
    try { tree=JSON.parse(returned) }
    catch { throw Error('Code Mode returned no tree: '+String(returned).slice(0,900)) }
    const events=output.trim().split('\n').map(JSON.parse)
    const calls=events.find(e=>e.type==='tool_use'&&e.part.tool==='execute')?.part.state.metadata?.metadata?.toolCalls
    if (Array.isArray(calls)) {
      const names=calls.map(c=>c.tool).sort()
      console.log('Nested calls:',names.join(', '))
      assert.deepEqual(names,['elyx.design_tree','elyx.design_tree','intel.symbol_definition','okf.external_references'])
      assert.ok(calls.every(c=>c.status==='completed'))
    }
    assert.equal(tree.document,'progress.md')
    assert.equal(tree.branches.length,2)
    const heights={}
    for(const {design,definition} of tree.branches) {
      heights[design.occurrence]=design.height
      assert.equal(design.component,'controls.elyx#progress')
      assert.equal(design.token,'controls.elyx#colors.accent')
      assert.equal(design.value,'rgb(96 66 205 / 1)')
      assert.deepEqual(definition,{file:'progress.js',symbol:'drawProgress',row:1})
    }
    assert.deepEqual(heights,{'screen.elyx#bar':5,'screen.elyx#secondary':7})
    console.log(JSON.stringify(tree,null,2))
    console.log('PASS: both occurrences and their shared definition returned through Code Mode')
  } finally {
    provider?.stop(true)
    rmSync(dir,{recursive:true,force:true})
  }
}
