import {spawn,execFileSync} from 'node:child_process'
import {connect} from 'node:net'
import {setTimeout as wait} from 'node:timers/promises'
import {existsSync,mkdirSync,readdirSync,writeFileSync,readFileSync,utimesSync} from 'node:fs'
import {strict as assert} from 'node:assert'
import {chromium} from 'playwright'
import {extractFrame} from './kit/demo-kit.mjs'

export async function dashboard(root,env,dir,guard) {
 guard()
 const binary=root+'/bin/arb'
 const run=(cmd,...args)=>execFileSync(cmd,args,{env,cwd:env.HOME,encoding:'utf8'})
 const arb=(...args)=>run(binary,...args)
 mkdirSync(env.XDG_CONFIG_HOME+'/arboretum',{recursive:true})
 writeFileSync(env.XDG_CONFIG_HOME+'/arboretum/config.toml','[dashboard]\nport = 18443\n')
 env.ARB_VERIFY='1'
 const nss=env.HOME+'/.pki/nssdb'
 mkdirSync(nss,{recursive:true})
 env.CAROOT=env.HOME+'/ca'; mkdirSync(env.CAROOT,{recursive:true}); run('mkcert','-cert-file',env.HOME+'/leaf.crt','-key-file',env.HOME+'/leaf.key','worktrees.localhost')
 const ca=run('mkcert','-CAROOT').trim()
 assert(ca.startsWith(env.HOME+'/'))
 if(!readFileSync(env.HOME+'/.marker','utf8').includes('arb-demo'))throw Error('wrong sandbox')
 for(const d of [nss,env.XDG_DATA_HOME+'/pki/nssdb']){
 mkdirSync(d,{recursive:true})
 run('certutil','-A','-d','sql:'+d,'-n','Arboretum','-t','C,,','-i',ca+'/rootCA.pem')
 }
 const branch='demo/remove'
 const checkout=arb('create',branch,'--git-only').trim()
 assert(checkout.startsWith(env.WT_HOME+'/'))
 arb('reserve',branch,'--agent','Demo')
 // Simulate older activity only in the isolated demo repository.
 for(const [path,minutes] of [[checkout,85],[env.HOME+'/projects/cedar',1550],[env.HOME+'/linked/menu',3100]]){
  const log=run('git','-C',path,'rev-parse','--path-format=absolute','--git-path','logs/HEAD').trim()
  assert(log.startsWith(env.HOME+'/projects/cedar/.git/'))
  const stamp=Date.now()/1000-minutes*60
  utimesSync(log,stamp,stamp)
 }
 const server=spawn(binary,['dashboard','serve'],{env,cwd:env.HOME,stdio:'inherit'})
 let browser
 try{
 for(let i=0;i<80;i++){
 if(server.exitCode!==null)throw Error('Dashboard startup failed')
 try{await wait(150);arb('dashboard','status');break}catch{}
 }
 const socket=connect(env.XDG_DATA_HOME+'/arboretum/dashboard.sock')
 socket.write('!\n')
 const link=await new Promise((ok,fail)=>{socket.on('error',fail);socket.on('data',data=>ok(JSON.parse(data)))})
 const viewport={width:1550,height:790}
 browser=await chromium.launch({env:{...process.env,...env}})
 const page=await browser.newPage({viewport})
 await page.goto(link)
 await page.locator('tbody tr').first().waitFor()
 await page.getByText('VERIFY',{exact:true}).waitFor()
 assert.equal(await page.evaluate(async url=>(await fetch(url)).status,link),403)
 assert.deepEqual(await page.evaluate(()=>[0,3600,3601,3900,86400,86401,172800,172801,259200].map(s=>ago(500000-s,500000))),
  ['0 min ago','60 min ago','1h00min ago','1h05min ago','24h00min ago','24h ago','48h ago','2d ago','3d ago'])
 for(const label of ['1h25min ago','25h ago','2d ago'])await page.getByText(label,{exact:true}).waitFor()
 await page.screencast.start({path:dir+'/dashboard.webm'})
 await page.waitForTimeout(1800)
 await page.locator('#filter').selectOption({label:'Unmanaged'})
 assert.equal(await page.locator('tbody tr').count(),1)
 await page.waitForTimeout(500)
 await page.locator('tbody tr').first().click()
 assert.equal(await page.locator('#detail .danger').count(),0)
 await page.waitForTimeout(1600)
 await page.locator('#detail button').click()
 await page.locator('#filter').selectOption({label:'All'})
 await page.locator('tbody input').check()
 const bulk=page.locator('#bulk')
 await bulk.getByText('Prune',{exact:true}).click()
 const dialog=page.locator('dialog')
 await dialog.getByText('Nothing to prune').waitFor()
 await page.waitForTimeout(1600)
 await dialog.getByText('Close',{exact:true}).click()
 await page.screenshot({path:dir+'/dashboard.png'})
 await bulk.getByText('Release',{exact:true}).click()
 await page.route('**/api',async route=>{
  if(route.request().postDataJSON().Op==='release')await wait(400)
  await route.continue()
 })
 await dialog.locator('[value=apply]').click()
 await page.locator('#progress').waitFor()
 assert(await page.locator('main').evaluate(el=>el.inert))
 await page.locator('#progress').waitFor({state:'hidden'})
 await page.locator('tbody input').check()
 await bulk.getByText('Prune',{exact:true}).click()
 await dialog.getByText(/No origin remote/).waitFor()
 await page.waitForTimeout(1800)
 await dialog.getByText('Close',{exact:true}).click()
 mkdirSync(checkout+'/.verify/evidence',{recursive:true})
 writeFileSync(checkout+'/.verify/evidence/demo.txt','preserve')
 await bulk.getByText('Delete worktree').click()
 await dialog.locator('[name=stopped]').check()
 await dialog.locator('[name=branch]').fill('wrong')
 assert(await dialog.locator('[value=apply]').isDisabled())
 await dialog.locator('[name=branch]').fill(branch)
 await page.screenshot({path:dir+'/delete.png'})
 await page.waitForTimeout(2000)
 await dialog.locator('[value=apply]').click()
 await page.getByText(/Delete worktree completed/).waitFor()
 assert(!existsSync(checkout))
 assert(!JSON.parse(arb('list','--json')).some(row=>row.branch===branch))
 const archives=env.XDG_DATA_HOME+'/arboretum/archives'
 const evidence=readdirSync(archives,{recursive:true}).find(name=>name.endsWith('/demo.txt'))
 assert.equal(readFileSync(archives+'/'+evidence,'utf8'),'preserve')
 await page.waitForTimeout(1000)
 await page.screencast.stop()
 await extractFrame(browser,dir+'/dashboard.webm',0,dir+'/dashboard-first.png',viewport)
 }finally{
 await browser?.close()
 if(server.exitCode===null){try{arb('dashboard','stop')}catch{server.kill()}}
 }
}
