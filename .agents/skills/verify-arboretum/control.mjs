import {dashboard} from './dashboard.mjs'
import {execFileSync} from 'node:child_process'
import {mkdirSync,writeFileSync,readFileSync,existsSync,lstatSync,rmSync} from 'node:fs'
import {resolve} from 'node:path'
import {strict as assert} from 'node:assert'
import {chromium} from 'playwright'
import {extractFrame} from './kit/demo-kit.mjs'

const root=resolve(import.meta.dirname,'../../..')
const base=root+'/.verify', home=base+'/sandbox', repo=home+'/projects/cedar'
const action=process.argv[2]
const env={HOME:home,PATH:process.env.PATH,GIT_CONFIG_NOSYSTEM:'1',WT_ROOTS:home+'/projects',WT_HOME:home+'/linked',XDG_CONFIG_HOME:home+'/config',XDG_DATA_HOME:home+'/data',XDG_STATE_HOME:home+'/state'}
const run=(bin,...args)=>execFileSync(bin,args,{cwd:home,env,encoding:'utf8'})
const git=(...args)=>run('git','-C',repo,...args)
const arb=(...args)=>run(root+'/bin/arb',...args)
for(const p of [base,home,base+'/evidence'])if(existsSync(p))assert(!lstatSync(p).isSymbolicLink())
function guard(){
 assert.equal(readFileSync(home+'/.marker','utf8'),'arb-demo')
 assert.equal(git('rev-parse','--show-toplevel').trim(),repo)
}
function launch(){
 mkdirSync(repo,{recursive:true})
 writeFileSync(home+'/.marker','arb-demo')
 git('init','-q','-b','feature/search')
 git('-c','user.name=Demo','-c','user.email=demo@example.org','commit','-qm','Initial','--allow-empty')
 git('worktree','add','-q','-b','fix/menu',home+'/linked/menu')
}
if(action==='on'&&!existsSync(home))launch()
guard()
if(action==='reset'||action==='off'){
 rmSync(home,{recursive:true})
 if(action==='reset')launch()
}
if(action==='dashboard'){const branch=execFileSync('git',['-C',root,'branch','--show-current'],{encoding:'utf8'}).trim().replaceAll('/','-')||'detached';const dir=base+'/evidence/'+branch;mkdirSync(dir,{recursive:true});assert(!lstatSync(dir).isSymbolicLink());await dashboard(root,env,dir,guard)}
if(action==='demo'){
 const journey=JSON.parse(readFileSync(new URL('journeys/inventory.json',import.meta.url)))
 const branch=execFileSync('git',['-C',root,'branch','--show-current'],{encoding:'utf8'}).trim().replaceAll('/','-')||'detached'
 const dir=base+'/evidence/'+branch
 mkdirSync(dir,{recursive:true})
 assert(!lstatSync(dir).isSymbolicLink())
 const before=git('worktree','list','--porcelain')
 const output=arb(...journey.command)
 const rows=JSON.parse(arb('list','--json'))
 assert.deepEqual(rows.map(t=>t.branch),journey.branches)
 assert.deepEqual(rows.map(t=>t.kind),['Primary','Linked'])
 assert.equal(before,git('worktree','list','--porcelain'))
 const browser=await chromium.launch()
 try{
 const viewport={width:1200,height:420}
 const ctx=await browser.newContext({viewport,recordVideo:{dir,size:viewport}})
 const page=await ctx.newPage()
 await page.setContent('<style>body{background:#09261e;color:#effaf6;margin:48px;font:18px monospace}b{color:#8ce4b5}pre{line-height:2}small{color:#a7d6bf}</style><b>ARBORETUM / VERIFY</b>　 01　 Découvrir les worktrees Git<pre>$ arb list</pre><small></small>')
 await page.waitForTimeout(800)
 await page.evaluate(out=>{document.querySelector('pre').textContent+=String.fromCharCode(10)+out;document.querySelector('small').textContent='↳ Un dépôt · deux worktrees · rôle indépendant de la branche'},output.replaceAll(home,'~'))
 await page.screenshot({path:dir+'/inventory.png'})
 await page.waitForTimeout(2200)
 const video=page.video()
 await ctx.close()
 await video.saveAs(dir+'/inventory.webm')
 await video.delete()
 await extractFrame(browser,dir+'/inventory.webm',0,dir+'/first.png',viewport)
 writeFileSync(dir+'/proof.md','# Inventaire\n\nSortie réelle de la CLI affichée dans Chromium sur un dépôt isolé. Les branches Primary et Linked correspondent à l’inventaire JSON. Les métadonnées Git sont inchangées.\n\n![Résultat](inventory.png)\n\n[Enregistrement](inventory.webm)\n')
 }finally{await browser.close()}
}
console.log(JSON.stringify({action,ok:true}))
