# Throwaway: compare three inventory layouts via ?variant=A.2.1 to A.2.3 with simulated data only.
from pathlib import Path
src = Path(__file__).with_name('index.html').read_text()
src = src[:src.index('async function api')] + """
async function api(){
if(all.length)return inventory()
return Object.entries({'repertorium':['develop','feat/catalogue','fix/import','docs/api'],'budgetorium':['main','feat/easyadmin-5-10'],'ai-tooling':['main','fix/session-start'],'arboretum':['main','feat/discovery','ui/dashboard'],'packages/behat-toolkit':['main'],'tonalytics':['master','poc/pytest-cov-impact'],'contrepoint':['master']}).flatMap(([project,branches])=>branches.map((branch,i)=>{
const iHasProfile=["repertorium","budgetorium"].includes(project),running=iHasProfile&&i===1&&['repertorium','budgetorium'].includes(project)
return {project,branch,kind:i?'Linked':'Primary',iHasProfile,State:running?'running':iHasProfile?'stopped':'—',Agent:running?'Codex':'',Until:Date.now()/1000+900,Profiles:iHasProfile?{qa:running?'running':'stopped'}:{},Reason:i===3?'eligible':iHasProfile?'active':'—',Activity:Date.now()/1000-3600*(project.length+i),Created:Date.now()/1000-864000,Memory:running?346000000:0,Forge:i===3?'merged':i?'open':'',Dirty:branch.startsWith('feat'),path:i?'~/worktrees/'+project+'/'+branch:'~/www/'+project,head:'abcdef1234'}
}))
}
""" + src[src.index('const external'):]
src=src[:src.index(" selected=new Set([...selected]")]
src=src.replace('{{if .}}<strong>VERIFY</strong>{{end}}','').replace("items.some(x=>x.State==='running')?'Running':'All'","'All'").replace("external(x)?'Unmanaged':'',","").replace(",['Unmanaged',items.filter(external).length,'warn']","").replace("<option>Unmanaged</option>","").replace("Prunable","Cleanup")
src=src[:src.index("const external")] + src[src.index("const badge"):]
src=src.replace('<aside id="detail" hidden></aside>','').replace("$('detail').hidden=true","").replace("selected=new Set(items.filter(x=>x.Managed&&x.State==='running'))","")
src+=r'''
 const rows=$('rows')
 rows.textContent=visible.length?'':'No matching worktrees.'
 for(const p of new Set(visible.map(x=>x.project))){
  const group=visible.filter(x=>x.project===p)
  const d=document.createElement('details')
  d.open=!folded.has(p)||!!$('query').value
  const count=(label,fn)=>{const k=group.filter(fn).length;return k?'　'+k+' '+label:''}
  d.innerHTML='<summary>'+(split(settings.pins).includes(p)?'★ ':'')+esc(p)+'　<small>'+group.length+' worktree'+(group.length===1?'':'s')+'</small><span class="recap">'+count('running',x=>x.State==='running')+count('reserved',x=>x.Agent)+count('dirty',x=>x.Dirty)+'</span></summary><table><thead><tr><th></th><th>Branch</th><th>Type</th><th>Activity</th><th>Environment</th><th>Agent</th><th>Review</th><th>Memory</th><th>Cleanup</th><th></th></tr></thead><tbody></tbody></table>'
  d.ontoggle=()=>d.open?folded.delete(p):folded.add(p)
  for(const x of group){
   const body=d.querySelector('tbody'),r=body.insertRow(),active=x===focusRow
   r.innerHTML=['','<button class="link" aria-expanded="'+active+'">'+(active?'▾ ':'▸ ')+'<code>'+esc(x.branch)+'</code></button>'+(x.Dirty?' <b title="Dirty" style="color:var(--gold)">●</b>':''),x.kind==='Primary'?'<em>◆ Primary</em>':'↳ Linked',ago(x.Activity),x.State==='—'?'—':state(x.State),x.Agent?badge(x.Agent,'info'):'—',x.Forge?state(x.Forge):'—',x.Memory?'330 MB':'—',x.Reason==='eligible'?badge('candidate','merged'):'—','<button class="more" aria-label="Actions">⋯</button>'].map(c=>'<td>'+c+'</td>').join('')
   r.onclick=e=>{if(e.target.closest('.more'))return menu(x);focusRow=active?null:x;tab=0;draw()}
   if(active){
    r.className='current'
    const cell=body.insertRow().insertCell()
    cell.colSpan=10;cell.className='expanded'
    renderDetail(x,cell)
   }
  }
  rows.append(d)
 }
}
const folded=new Set(['budgetorium','ai-tooling','tonalytics'])
let focusRow,tab=0
const names=['A.2.1 · Fiches','A.2.2 · Parcours','A.2.3 · Matrice']
let n=Math.max(0,names.findIndex(v=>v.startsWith(new URLSearchParams(location.search).get('variant')||'A.2.1')))
let page='',target,section=0,all=[],draft
const defaults={roots:'~/www, ~/www/packages',pins:'repertorium, budgetorium',exclude:'exemple-archive',duration:20,git:3,env:3}
let settings={...defaults}
const split=v=>v.split(',').map(s=>s.trim()).filter(Boolean)
function inventory(){
 const pins=split(settings.pins),roots=split(settings.roots)
 const rank=x=>pins.includes(x.project)?pins.indexOf(x.project):999
 return all.filter(x=>roots.includes(x.project.includes('/')?'~/www/packages':'~/www')&&!split(settings.exclude).includes(x.project)).sort((a,b)=>rank(a)-rank(b))
}
function cycle(step){
 n=(n+step+3)%3
 $('label').textContent=names[n]
 document.body.className='v'+n
 history.replaceState(null,'','?variant='+names[n].slice(0,5))
 draw()
 if($('decision').open)panel()
}
const help={
 Primary:'Worktree d’origine, quelle que soit sa branche.',
 Linked:'Worktree supplémentaire, créée avec Git ou un autre outil.',
 Reserve:'Signaler aux agents que cette worktree est utilisée.',
 Release:'Libérer la réservation sans arrêter les services.',
 Start:'Démarrer les services associés à cette worktree.',
 Stop:'Arrêter les services. Le dossier et les données restent en place.',
 Remove:'Retirer la worktree liée en conservant la branche.',
 Prune:'Nettoyer les références Git obsolètes de dossiers disparus.',
 Cleanup:'Repérer les worktrees candidates au nettoyage. Une revue clôturée peut être non fusionnée.',
 Destroy:'Supprimer la worktree et ses ressources associées. Le périmètre exact reste à définir.'
 ,Lock:'Protection Git contre le retrait et le nettoyage. Indépendante de la réservation.',
 Absent:'Aucun environnement préparé.',Stopped:'Services arrêtés, ressources conservées.',Running:'Services en cours d’exécution.'
}
const icons={Start:'▶',Stop:'■',Reserve:'◷',Release:'↗',Destroy:'✕',Remove:'−',Primary:'◆',Linked:'↳',Lock:'▣',Prune:'⌁',Cleanup:'◎',Absent:'○',Running:'●',Stopped:'◧'}
const tone=a=>['Remove','Destroy'].includes(a)?'risk':['Stop','Stopped','Lock'].includes(a)?'amber':['Start','Running','Primary'].includes(a)?'green':'blue'
const icon=a=>'<i class="'+tone(a)+'">'+icons[a]+'</i>'
const buttons=list=>list.map(a=>'<button class="op '+tone(a)+'" data-op="'+a+'">'+icon(a)+a+'</button>').join(' ')
function openPage(p,x){
 if(p==='Actions'&&!x)return;page=p;target=x;section=0;draft={...settings};panel()
}
function menu(x){openPage('Actions',x)}
function panel(){
 const m=$('decision')
 m.innerHTML='<div class="top"><b>'+names[n]+'</b><button onclick="cycle(-1)">←</button><button onclick="cycle(1)">→</button><span style="flex:1"></span><button onclick="this.closest(\'dialog\').close()">Fermer ×</button></div><div class="inner"><h2>'+page+'</h2><p class="sub">'+(target?esc(target.project+' / '+target.branch):page==='Configuration'?'Préférences personnelles · simulation sans écriture':'Repères Git et actions Arboretum')+'</p><div id="content"></div></div>'
 if(page==='Configuration')config()
 else if(page==='Glossaire')gloss()
 else actionPanel()
 if(!m.open)m.showModal()
}
const flow=(a,b,c)=>'<div class="flow">'+[a,b,c].map(k=>'<strong>'+icon(k)+k+'</strong>').join('<span>→</span>')+'</div>'
function tabs(labels){
 return '<nav>'+labels.map((s,i)=>'<button aria-pressed="'+(i===section)+'" onclick="section='+i+';panel()">'+s+'</button>').join('')+'</nav>'
}
function gloss(){
 const groups=[['Primary','Linked','Lock'],['Absent','Running','Stopped','Start','Stop'],['Reserve','Release'],['Remove','Destroy','Cleanup','Prune']]
 if(n===2){
 const effects=[['Start','Conservé','Démarrage','Conservée'],['Stop','Conservé','Arrêt','Conservée'],['Release','Conservé','Inchangés','Libérée'],['Remove','Retiré','À vérifier','À vérifier'],['Destroy','Retiré','Supprimés','À vérifier'],['Prune','Déjà absent','Inchangés','Inchangée']]
 $('content').innerHTML='<div class="matrix effects"><b>Action</b><b>Dossier</b><b>Services</b><b>Réservation</b>'+effects.map(([a,...cols])=>'<b>'+icon(a)+a+'</b>'+cols.map(c=>'<span>'+c+'</span>').join('')).join('')+'</div><h3>Index des termes</h3>'+Object.keys(help).sort().map(a=>'<article><b>'+icon(a)+a+'</b><span>'+help[a]+'</span></article>').join('')
 return
 }
 const labels=['Worktrees','Environnement','Réservation','Nettoyage']
 const diagrams=['<pre>◆ Primary   develop\n├─ ↳ Linked   feat/catalogue\n└─ ↳ Linked   fix/import</pre>',flow('Absent','Running','Stopped')+'<p>Start démarre les services. Stop conserve les volumes. Une reprise reste possible.</p>','<pre>Disponible → Reserve → Réservée → Release → Disponible</pre>'+'<p>La réservation et les services sont indépendants. Libérer laisse les services en marche.</p>','<pre>Worktree présente  →  Remove ou Destroy\nDossier disparu    →  Prune si Git le permet</pre>']
 const entry=a=>'<article><b>'+icon(a)+a+'</b><span>'+help[a]+'</span></article>'
 $('content').innerHTML=n===1?tabs(labels)+diagrams[section]+groups[section].map(entry).join(''):'<div class="grid">'+groups.map((g,i)=>'<section><h3>'+labels[i]+'</h3>'+g.map(entry).join('')+'</section>').join('')+'</div>'
}
function actionPanel(){
 const x=target,list=[...actions(x),...(x.kind==='Linked'?['Remove','Destroy']:[])]
 const effects={Start:['Conservé','Démarrage'],Stop:['Conservé','Arrêt'],Reserve:['Conservé','Inchangé'],Release:['Conservé','Inchangé'],Remove:['Retiré','À vérifier'],Destroy:['Retiré','Supprimé']}
 const item=a=>'<article>'+buttons([a])+'<span>'+help[a]+'</span></article>'
 $('content').innerHTML=(n===0?'<div class="grid">'+list.map(item).join('')+'</div>':n===1?'<h3>Travailler ici</h3>'+actions(x).map(item).join('')+(x.kind==='Linked'?'<h3 style="color:var(--red)">Retirer ce dossier</h3>'+list.slice(-2).map(item).join(''):''):'<div class="matrix"><b>Action</b><b>Dossier Git</b><b>Environnement</b>'+list.map(a=>buttons([a])+effects[a].map(v=>'<span>'+v+'</span>').join('')).join('')+'</div>')+'<p>Démo · les suppressions sont désactivées.</p><div id="notice"></div>'
 bind($('content'),x)
}
const fields=[['roots','Racines','Dossiers à explorer'],['pins','Épinglés','Ordre de priorité'],['exclude','Exclus','Projets masqués'],['duration','Réservation','Durée en minutes'],['git','Worktrees liées','Maximum par projet, hors Primary'],['env','Environnements préparés','Maximum par projet, arrêtés compris']]
function config(){
 const group=k=>['git','env'].includes(k)?2:k==='duration'?1:0
 const labels=['Découverte','Agents','Limites']
 const field=([k,title,hint])=>'<label><b>'+title+'</b><small>'+hint+'</small><input name="'+k+'" '+(typeof defaults[k]==='number'?'type="number" min="1" required':'type="text"')+' value="'+esc(draft[k])+'"><small id="source'+k+'"></small></label>'
 $('content').innerHTML='<form>'+(n===0?'<div class="grid">'+labels.map((s,i)=>'<section><h3>'+s+'</h3>'+fields.filter(([k])=>group(k)===i).map(field).join('')+'</section>').join('')+'</div>':n===1?tabs(labels).replaceAll('<button ','<button type="button" ')+fields.filter(([k])=>group(k)===section).map(field).join('')+'<pre id="preview"></pre>':fields.map(field).join(''))+'<p>Listes séparées par des virgules · limites simulées par projet</p><details><summary>Projet · repertorium · 2 valeurs spécifiques</summary><article><b>Base Git</b><code>origin/develop</code></article><article><b>Profil</b><code>qa</code></article><p>arboretum.toml · lecture seule dans la démo</p></details><footer><button type="button" id="reset">Réinitialiser la démo</button><button class="primary">Appliquer</button></footer></form>'
 const form=$('content').querySelector('form')
 function update(){
 for(const el of form.querySelectorAll('input')){
 const k=el.name
 draft[k]=el.type==='number'?Number(el.value):el.value
 $('source'+k).textContent=draft[k]!==settings[k]?'Modifié':group(k)===0?'Personnel':draft[k]===defaults[k]?'Par défaut':'Personnalisé'
 }
 if($('preview'))$('preview').textContent=section===2?'Primary + '+draft.git+' Linked maximum · '+draft.env+' environnements supplémentaires':section===1?'Réservation de '+draft.duration+' min':'★ '+split(draft.pins).join('  →  ')
 }
 form.oninput=update;update()
 $('reset').onclick=()=>{draft={...defaults};config()}
 form.onsubmit=e=>{e.preventDefault();if(['git','env','duration'].some(k=>!Number.isInteger(draft[k])||draft[k]<1))return alert('Valeur entière positive requise');settings={...draft};$('decision').close();refresh()}
}
function actions(x){
 return [x.Agent?'Release':'Reserve',...(x.State==='—'?[]:[x.State==='running'?'Stop':'Start'])]
}
function bind(el,x){
 el.querySelectorAll('[data-op]').forEach(b=>b.onclick=()=>{
  const a=b.dataset.op
  if(a==='Remove'||a==='Destroy')return $('notice').textContent=help[a]+' Simulation uniquement.'
  if(a==='Release'||a==='Reserve')x.Agent=x.Agent?'':'Moi'
  else {x.State=a==='Start'?'running':'stopped';x.Memory=a==='Start'?346000000:0;x.Profiles.qa=x.State}
  $('decision').close()
  refresh()
 })
}
function renderDetail(x,cell){
 const path='<code>'+esc(x.path)+'</code>'
 const git='HEAD '+x.head.slice(0,7)+' · '+(x.Dirty?'3 fichiers modifiés':'Dossier propre')
 const review=x.Forge?'Revue '+x.Forge+' · '+(x.Dirty?'2 commits locaux':'À jour'):'Aucune revue associée'
 const env=x.State==='—'?'Aucun profil détecté':'QA · '+x.State+(x.Memory?' · 3 conteneurs · 330 MB':' · volumes conservés')
 const agent=x.Agent?'Réservée par '+x.Agent:'Disponible'
 const ops=actions(x)
 const parts=[['Git',path,git,review],['Environnement',env,x.Memory?'Preview · localhost':'',buttons(ops.slice(1))],['Réservation',agent,'',buttons(ops.slice(0,1))]]
 cell.innerHTML='<div class="columns">'+parts.map(([title,...lines])=>'<section><strong>'+title+'</strong>'+lines.filter(Boolean).map(l=>'<div>'+l+'</div>').join('')+'</section>').join('')+'</div>'
 bind(cell,x)
}
document.addEventListener('keydown',e=>{
 if(e.target.closest('input,textarea,select,[contenteditable]'))return
 if(e.key==='ArrowRight'||e.key==='ArrowLeft')cycle(e.key==='ArrowRight'?1:-1)
})
$('time').before($('query'))
for(const [title,glyph] of [['Actions','☷'],['Glossaire','▤'],['Configuration','⚙']]){
 $('time').before(Object.assign(document.createElement('button'),{textContent:glyph+' '+title,onclick:()=>openPage(title,title==='Actions'?items.includes(focusRow)?focusRow:items[0]:null)}))
}
document.querySelector('main nav').prepend($('stats'))
api().then(data=>{all=data;focusRow=data[1];refresh().then(()=>cycle(0))})
</script></html>'''
src=src.replace('<script>','''<div id="switch"><button onclick="cycle(-1)">←</button><span>Prototype · démo　<b id="label"></b></span><button onclick="cycle(1)">→</button></div>
<style>
body{font-size:13px;padding-bottom:80px}header{padding:7px 2%;flex-wrap:wrap}header b{font-size:18px}#query{max-width:480px;margin-left:2%}main{width:96%;margin:8px auto}h1,#bulk,#time,td:first-child:has(input){display:none}header button:first-of-type{margin-left:auto}nav,#stats{gap:5px;margin:0}#stats{margin-right:auto}button,input,select,#stats button{padding:4px 9px}#stats b{font-size:14px}details{margin:8px 0;border-radius:8px}summary{padding:5px 12px;background:var(--soft)}td,th{padding:4px 10px}td:nth-child(1),th:nth-child(1){display:none}td:nth-child(2){width:24%}em{font-weight:bold;white-space:nowrap}#switch{position:fixed;bottom:15px;left:50%;transform:translateX(-50%);background:#201c36;color:white;border:1px solid #fff6;box-shadow:0 6px 25px #0003;border-radius:40px;padding:5px;display:flex;align-items:center;gap:14px;white-space:nowrap;z-index:5}#switch button{border-radius:50%;color:#191333;background:#ffdb78;font-size:17px}
details[open] .recap{display:none}.recap{font-weight:500;font-size:12px;color:var(--muted)}
td.expanded{display:table-cell;white-space:normal;padding:8px 18px 10px 32px;cursor:default}
.current,.expanded,.expanded:hover{background:color-mix(in srgb,var(--soft) 55%,var(--panel));box-shadow:inset 3px 0 var(--accent)}
.more{padding:0 7px}.strip,.columns{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}
.columns{align-items:stretch}.columns section{flex:auto;line-height:1.9}.columns section+section{padding-left:18px;border-left:1px solid var(--line)}
.expanded nav{margin-bottom:10px}.expanded nav button{border:0;background:transparent}.expanded button[aria-pressed=true]{box-shadow:inset 0 -2px var(--accent);color:var(--accent)}
dialog{width:min(820px,95vw);padding:0;max-height:88vh;box-shadow:0 20px 70px #0003}
.top,.flow{display:flex;align-items:center;gap:8px;background:var(--soft);padding:12px 20px}
.top{position:sticky;top:0;z-index:1}.inner{padding:18px 24px}.sub{margin:2px 0 16px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(300px,100%),1fr));gap:14px}
h3{font-size:14px;color:var(--accent);margin:10px 0}
article,.matrix{display:grid;grid-template-columns:145px 1fr;gap:12px;align-items:center;padding:11px 0;border-bottom:1px solid var(--line)}
article span{line-height:1.55}.matrix{grid-template-columns:1fr 1fr 1fr;gap:16px}
.blue{--ink:var(--blue)}.amber{--ink:var(--gold)}.risk{--ink:var(--red)}.green{--ink:var(--accent)}
.op,i{color:var(--ink);background:color-mix(in srgb,var(--ink) 9%,var(--panel));border-color:color-mix(in srgb,var(--ink) 32%,var(--panel))}
.op{width:max-content}.op:hover{box-shadow:0 0 0 1px var(--ink)}
i{display:inline-grid;place-items:center;font: bold 15px system-ui;width:26px;height:26px;border-radius:8px;margin-right:8px}
.op i{width:16px;height:18px;background:none;margin-right:5px}
.v0 .grid section,.v0 article:has(button){border:1px solid var(--line);border-radius:11px;padding:12px;background:var(--bg)}
.v0 article{display:flex;align-items:start;flex-direction:column;gap:5px}.v0 article:last-child{border:0}
.v0 section:first-child:has(input){grid-row:span 2}
label small{display:block;color:var(--muted);font-size:12px}
form label input{width:100%;margin:4px 0;padding:7px 10px}
form label small:last-child{color:var(--blue)}
.v2 .grid{display:block}.v2 label{display:grid;grid-template-columns:1fr 1.35fr 105px;align-items:center;gap:0 16px;margin:0;padding:8px 0;border-bottom:1px solid var(--line)}
.v2 label small:first-of-type{grid-column:1}.v2 label input,.v2 label small:last-child{grid-row:1/3;grid-column:2}.v2 label small:last-child{grid-column:3}
.v1 dialog{width:min(665px,95vw)}#content nav{margin-bottom:16px}#content [aria-pressed=true]{background:var(--accent);color:var(--panel)}
pre,.flow,#notice:not(:empty){padding:16px;background:var(--soft);border-radius:10px;line-height:1.8;white-space:pre-wrap;overflow-wrap:anywhere}
.flow{justify-content:space-around;flex-wrap:wrap}
.matrix.effects{grid-template-columns:repeat(4,1fr);overflow:auto}.v2 article{padding:7px 0}dialog footer{position:sticky;bottom:0;background:var(--panel);padding:12px 0}
@media(max-width:600px){.v2 label,article{display:block}.inner{padding:12px}.matrix{gap:4px}article span{display:block}}
</style><script>''')
Path(__file__).with_name('prototype-ui.html').write_text(src)
