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
 const primary=env.HOME+'/projects/cedar'
 writeFileSync(primary+'/arboretum.toml',`bootstrap = ["true"]
clean = ["sleep","6"]
[primary]
up = ["true"]
status = ["echo", '{"state":"running","url":"https://cedar.localhost/"}']
`)
 arb('trust',primary,'--approve')
 const branch='demo/remove'
 const checkout=arb('create',branch,'--git-only').trim()
 assert(checkout.startsWith(env.WT_HOME+'/'))
 arb('bootstrap',branch)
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
 page.setDefaultTimeout(7500)
 page.on('pageerror',console.error)
 await page.goto(link)
 await page.locator('tbody tr').first().waitFor()
 await page.getByText('VERIFY',{exact:true}).waitFor()
 assert.equal(await page.evaluate(async url=>(await fetch(url)).status,link),403)
 assert.deepEqual(await page.evaluate(()=>[0,3600,3601,3900,86400,86401,172800,172801,259200].map(s=>ago(500000-s,500000))),
  ['0 min ago','60 min ago','1h00min ago','1h05min ago','24h00min ago','24h ago','48h ago','2d ago','3d ago'])
 for(const label of ['1h25min ago','25h ago','2d ago'])await page.getByText(label,{exact:true}).waitFor()
 await page.locator('a[href="https://cedar.localhost/"]').waitFor()
 await page.screenshot({path:dir+'/url.png'})
 await page.locator('th[data-key=branch]').click()
 assert.match(await page.locator('tbody tr').first().innerText(),/Primary/)
 assert.equal(await page.locator('th[data-key=Created]').count(),0)
 await page.context().grantPermissions(['clipboard-read','clipboard-write'])
 await page.getByRole('button',{name:'Copy URL'}).click()
 assert.equal(await page.evaluate(()=>navigator.clipboard.readText()),'https://cedar.localhost/')
 await page.screenshot({path:dir+'/sort.png'})
 await page.locator('th[data-key=branch]').click()
 await page.screencast.start({path:dir+'/dashboard.webm'})
 await page.waitForTimeout(1800)
 await page.locator('#filter').selectOption({label:'Linked'})
 assert.equal(await page.locator('tbody tr').count(),2)
 await page.locator('tbody tr').first().click()
 assert.equal(await page.locator('.columns section').count(),3)
 await page.locator('#filter').selectOption({label:'All'})
 await page.locator('summary').first().click()
 await page.locator('.recap').first().waitFor()
 await page.locator('summary').first().click()
 await page.locator('.columns').waitFor()
 await page.screenshot({path:dir+'/dashboard.png'})
 await page.locator('header').getByText(/Settings/).click()
 const dialog=page.locator('dialog')
 await dialog.locator('[aria-label="limits.prepared"]').fill('4')
 await page.screenshot({path:dir+'/settings.png'})
 await dialog.getByText('Apply').click()
 await page.locator('#progress').waitFor({state:'hidden'})
 assert.equal(JSON.parse(arb('config','show'))['limits.prepared'].Value,'4')
 await page.locator('header').getByText(/Glossary/).click()
 await dialog.getByText('Cleanup',{exact:true}).click()
 await page.screenshot({path:dir+'/glossary.png'})
 await page.keyboard.press('Escape')
 await page.locator('#query').fill(branch)
 const row=page.locator('tbody tr').filter({has:page.locator('.more')})
 await row.locator('.more').click()
 await page.screenshot({path:dir+'/actions.png'})
 await page.keyboard.press('Escape')
 await row.locator('input').check()
 const bulk=page.locator('#bulk')
 await bulk.getByText(/Cleanup/).click()
 await dialog.getByText('Nothing to clean').waitFor()
 await dialog.getByText('Close',{exact:true}).click()
 await bulk.getByText(/Release/).click()
 await page.route('**/api',async route=>{
  if(route.request().postDataJSON().Op==='release')await wait(400)
  await route.continue()
 })
 await dialog.locator('[value=apply]').click()
 assert(!await page.locator('main').evaluate(el=>el.inert))
 await page.getByText(/Release completed/).waitFor()
 assert(await row.locator('input').isChecked())
 await page.locator('#progress').waitFor({state:'hidden'})
 await row.locator('input').check()
 await bulk.getByText(/Cleanup/).click()
 await dialog.getByText(/No origin remote/).waitFor()
 await page.waitForTimeout(1800)
 await dialog.getByText('Close',{exact:true}).click()
 mkdirSync(checkout+'/.verify/evidence',{recursive:true})
 writeFileSync(checkout+'/.verify/evidence/demo.txt','preserve')
 await page.locator('header').getByText(/Refresh/).click()
 await page.locator('#progress').waitFor({state:'hidden'})
 await row.locator('.more').click()
 await dialog.getByText(/Delete worktree/).click()
 assert.equal(await dialog.locator('[name=branch]').count(),0)
 assert(await dialog.locator('[value=apply]').isDisabled())
 await dialog.locator('[name=stopped]').check()
 await page.screenshot({path:dir+'/delete.png'})
 await page.waitForTimeout(2000)
 // Change an already dirty file after confirmation and require a fresh preview.
 writeFileSync(checkout+'/.verify/evidence/demo.txt','preserve latest')
 await dialog.locator('[value=apply]').click()
 await page.locator('#progress').waitFor({state:'hidden'})
 await page.getByText(/changed, review before removing/).waitFor()
 await page.locator('#progress').waitFor({state:'hidden'})
 assert(existsSync(checkout))
 await row.locator('.more').click()
 await dialog.getByText(/Delete worktree/).click()
 await dialog.locator('[name=stopped]').check()
 await dialog.locator('[value=apply]').click()
 await page.getByText(/Delete worktree · running/).waitFor()
 await page.screenshot({path:dir+'/pending.png'})
 await page.reload()
 await page.getByText(/Delete worktree · running/).waitFor()
 await page.locator('#query').fill('feature/search')
 await page.locator('th[data-key=branch]').click()
 await row.locator('.more').click()
 await dialog.getByText(/▶ Start/).click()
 await dialog.locator('[value=apply]').click()
 await page.getByText(/Start completed/).waitFor()
 assert(existsSync(checkout))
 await page.getByText(/Delete worktree completed/).waitFor()
 assert.equal(await page.locator('#query').inputValue(),'feature/search')
 assert(!existsSync(checkout))
 assert(!JSON.parse(arb('list','--json')).some(row=>row.branch===branch))
 const archives=env.XDG_DATA_HOME+'/arboretum/archives'
 const evidence=readdirSync(archives,{recursive:true}).find(name=>name.endsWith('/demo.txt'))
 assert.equal(readFileSync(archives+'/'+evidence,'utf8'),'preserve latest')
 await page.waitForTimeout(1000)
 await page.screencast.stop()
 await extractFrame(browser,dir+'/dashboard.webm',0,dir+'/dashboard-first.png',viewport)
 }finally{
 await browser?.close()
 if(server.exitCode===null){try{arb('dashboard','stop')}catch{server.kill()}}
 }
}
