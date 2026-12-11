package themebuild

// studioHTML is the preview studio page. __BASE__ is replaced with the
// session's secret base path.
const studioHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Theme preview · Tringify</title>
<style>
*{box-sizing:border-box}
html,body{height:100%}
body{margin:0;display:flex;flex-direction:column;color:#18181b;background:#f4f4f5;font:13px/1.45 -apple-system,BlinkMacSystemFont,"Inter","Segoe UI",sans-serif;-webkit-font-smoothing:antialiased}
button,input{font:inherit;color:inherit}
button{cursor:pointer}
:focus{outline:none}
.bar{height:56px;flex:none;display:grid;grid-template-columns:minmax(0,1fr) auto minmax(0,1fr);align-items:center;gap:16px;padding:0 16px;background:#fff;border-bottom:1px solid #e4e4e7}
.who{display:flex;align-items:center;gap:12px;min-width:0}
.mark{width:28px;height:28px;flex:none;border-radius:8px;background:#18181b;color:#fff;display:grid;place-items:center;font-weight:700;font-size:13px}
.who-text{min-width:0}
.name{font-size:14px;font-weight:600;line-height:1.2;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.sub{display:flex;align-items:center;gap:6px;margin-top:2px;color:#71717a;font-size:12px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.dot{width:7px;height:7px;flex:none;border-radius:50%;background:#a1a1aa}
.sub[data-state=live] .dot{background:#16a34a}
.sub[data-state=building] .dot{background:#d97706;animation:pulse 1.2s ease-in-out infinite}
.sub[data-state=failed] .dot{background:#dc2626}
@keyframes pulse{50%{opacity:.35}}
.picker{position:relative;width:min(420px,40vw)}
.pick{width:100%;height:36px;display:flex;align-items:center;gap:10px;padding:0 12px;background:#f4f4f5;border:1px solid transparent;border-radius:10px;text-align:left}
.pick:hover,.pick:focus-visible,.pick[aria-expanded=true]{background:#fff;border-color:#d4d4d8}
.pick-kind{color:#71717a;flex:none}
.pick-title{flex:1;min-width:0;font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.pick svg{flex:none;color:#71717a}
.menu{position:absolute;top:calc(100% + 6px);left:0;right:0;z-index:5;background:#fff;border:1px solid #e4e4e7;border-radius:12px;box-shadow:0 12px 32px rgba(24,24,27,.12),0 2px 6px rgba(24,24,27,.06);overflow:hidden}
.menu[hidden]{display:none}
.search{display:flex;align-items:center;gap:8px;padding:10px 12px;border-bottom:1px solid #f4f4f5;color:#71717a}
.search input{flex:1;border:0;background:transparent;font-size:13px;color:#18181b}
.list{max-height:min(60vh,440px);overflow:auto;padding:6px}
.group{padding:8px 8px 4px;color:#a1a1aa;font-size:11px;font-weight:600;letter-spacing:.04em;text-transform:uppercase}
.opt{width:100%;display:block;padding:7px 8px;border:0;border-radius:7px;background:transparent;text-align:left;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.opt:hover,.opt.active{background:#f4f4f5}
.opt[aria-selected=true]{font-weight:600}
.none{padding:16px 8px;color:#71717a;text-align:center}
.tools{display:flex;align-items:center;justify-content:flex-end;gap:8px}
.seg{display:flex;padding:3px;gap:2px;background:#f4f4f5;border-radius:10px}
.seg button,.icon{height:30px;display:flex;align-items:center;gap:6px;padding:0 10px;border:0;border-radius:7px;background:transparent;color:#52525b}
.seg button:hover,.icon:hover,.icon:focus-visible,.seg button:focus-visible{color:#18181b;background:#e4e4e7}
.seg button[aria-pressed=true]{background:#fff;color:#18181b;box-shadow:0 1px 2px rgba(24,24,27,.12)}
.icon{width:36px;height:36px;justify-content:center;padding:0;border-radius:10px}
.error{flex:none;margin:0;padding:12px 16px;white-space:pre-wrap;overflow-wrap:anywhere;background:#fef2f2;color:#7f1d1d;border-bottom:1px solid #fecaca;font:12px/1.5 ui-monospace,SFMono-Regular,Menlo,monospace;max-height:35vh;overflow:auto}
.error[hidden]{display:none}
.canvas{flex:1;min-height:0;display:flex;justify-content:center;padding:16px}
.frame{width:100%;height:100%;display:flex;background:#fff;border-radius:12px;overflow:hidden;box-shadow:0 0 0 1px #e4e4e7,0 8px 24px rgba(24,24,27,.06);transition:width .25s ease}
.canvas.mobile .frame{width:390px;max-width:100%;border-radius:20px;box-shadow:0 0 0 1px #d4d4d8,0 16px 40px rgba(24,24,27,.10)}
.canvas.mobile{padding:24px 16px}
iframe{flex:1;width:100%;height:100%;border:0;background:#fff}
iframe[hidden]{display:none}
.empty{margin:auto;color:#71717a;text-align:center;padding:40px}
.empty[hidden]{display:none}
@media(max-width:820px){.bar{grid-template-columns:minmax(0,1fr) auto;height:auto;padding:10px 12px;row-gap:10px}.picker{grid-column:1/-1;grid-row:2;width:100%}.seg .label{display:none}.canvas{padding:8px}}
</style></head><body>
<header class="bar">
 <div class="who"><div class="mark" aria-hidden="true">T</div><div class="who-text"><div class="name" id="name">Theme preview</div><div class="sub" id="sub" data-state="building" role="status"><span class="dot"></span><span id="status">Building your preview…</span></div></div></div>
 <div class="picker" id="picker">
  <button type="button" class="pick" id="pick" aria-haspopup="listbox" aria-expanded="false" disabled><span class="pick-kind" id="pick-kind"></span><span class="pick-title" id="pick-title">No pages yet</span><svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M4 6l4 4 4-4"/></svg></button>
  <div class="menu" id="menu" hidden><label class="search"><svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><circle cx="7" cy="7" r="4.5"/><path d="M10.5 10.5L14 14"/></svg><input id="find" type="text" placeholder="Find a page" autocomplete="off" spellcheck="false" aria-label="Find a page"></label><div class="list" id="list" role="listbox" aria-label="Preview page"></div></div>
 </div>
 <div class="tools">
  <div class="seg" role="group" aria-label="Preview width">
   <button type="button" data-device="desktop" aria-pressed="true" title="Desktop"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round" aria-hidden="true"><rect x="1.75" y="2.75" width="12.5" height="8.5" rx="1.5"/><path d="M5.5 14h5M8 11.25V14" stroke-linecap="round"/></svg><span class="label">Desktop</span></button>
   <button type="button" data-device="mobile" aria-pressed="false" title="Mobile"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><rect x="4.25" y="1.75" width="7.5" height="12.5" rx="1.75"/><path d="M7 12h2" stroke-linecap="round"/></svg><span class="label">Mobile</span></button>
  </div>
  <button type="button" class="icon" id="reload" title="Reload page" aria-label="Reload page"><svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13.25 8a5.25 5.25 0 1 1-1.54-3.71"/><path d="M13.25 2.75v2.5h-2.5"/></svg></button>
 </div>
</header>
<pre class="error" id="error" hidden></pre>
<main class="canvas" id="canvas"><div class="frame"><div class="empty" id="empty">Your theme will appear here after a successful build.</div><iframe id="preview" title="Rendered theme" sandbox="allow-scripts" referrerpolicy="no-referrer" hidden></iframe></div></main>
<script>
const base='__BASE__',frame=document.getElementById('preview'),pick=document.getElementById('pick'),menu=document.getElementById('menu'),list=document.getElementById('list'),find=document.getElementById('find');
let revision=-1,signature='',pages=[],current='',active=-1,shown=[];
function split(title){const i=title.indexOf(' · ');return i<0?['',title]:[title.slice(0,i),title.slice(i+3)]}
function label(){const p=pages.find(p=>p.path===current);const [kind,title]=p?split(p.title):['','No pages yet'];document.getElementById('pick-kind').textContent=kind;document.getElementById('pick-title').textContent=title||kind;pick.disabled=!pages.length}
function select(path,load){if(!pages.some(p=>p.path===path))return;current=path;sessionStorage.setItem(base,path);label();if(load)frame.src=path}
function render(){const q=find.value.trim().toLowerCase();const hit=pages.filter(p=>!q||p.title.toLowerCase().includes(q)),order=[];const by={};hit.forEach(p=>{const g=split(p.title)[0]||'Pages';if(!by[g]){by[g]=[];order.push(g)}by[g].push(p)});order.sort((a,b)=>(a==='Pages'?-1:b==='Pages'?1:0));shown=order.flatMap(g=>by[g]);list.replaceChildren();if(!shown.length){const d=document.createElement('div');d.className='none';d.textContent='No matching pages';list.append(d);return}let group=null;shown.forEach((p,i)=>{const [kind,title]=split(p.title);const g=kind||'Pages';if(g!==group){group=g;const h=document.createElement('div');h.className='group';h.textContent=g;list.append(h)}const b=document.createElement('button');b.type='button';b.className='opt'+(i===active?' active':'');b.setAttribute('role','option');b.setAttribute('aria-selected',String(p.path===current));b.textContent=title||kind;b.addEventListener('click',()=>{select(p.path,true);close()});list.append(b)})}
function open(){if(pick.disabled)return;menu.hidden=false;pick.setAttribute('aria-expanded','true');find.value='';active=Math.max(0,pages.findIndex(p=>p.path===current));render();find.focus();list.querySelector('.active')?.scrollIntoView({block:'nearest'})}
function close(){menu.hidden=true;pick.setAttribute('aria-expanded','false')}
pick.addEventListener('click',()=>menu.hidden?open():close());
find.addEventListener('input',()=>{active=0;render()});
find.addEventListener('keydown',e=>{if(e.key==='ArrowDown'||e.key==='ArrowUp'){e.preventDefault();if(!shown.length)return;active=(active+(e.key==='ArrowDown'?1:-1)+shown.length)%shown.length;render();list.querySelector('.active')?.scrollIntoView({block:'nearest'})}else if(e.key==='Enter'){e.preventDefault();if(shown[active]){select(shown[active].path,true);close();pick.focus()}}else if(e.key==='Escape'){close();pick.focus()}});
document.addEventListener('click',e=>{if(!document.getElementById('picker').contains(e.target))close()});
window.addEventListener('message',event=>{if(event.source!==frame.contentWindow||event.data?.type!=='tringify-preview-page')return;select(event.data.path,false)});
document.querySelectorAll('[data-device]').forEach(button=>button.addEventListener('click',()=>{document.getElementById('canvas').classList.toggle('mobile',button.dataset.device==='mobile');document.querySelectorAll('[data-device]').forEach(b=>b.setAttribute('aria-pressed',String(b===button)))}));
document.getElementById('reload').addEventListener('click',()=>{if(current)frame.src=current});
function status(state,text){const s=document.getElementById('sub');s.dataset.state=state;document.getElementById('status').textContent=text}
async function update(){try{const response=await fetch(base+'/state');if(!response.ok)throw Error();const state=await response.json();document.getElementById('name').textContent=state.name;const err=document.getElementById('error');err.hidden=!state.error;err.textContent=state.error||'';if(state.error)status('failed',state.revision?'Build failed · showing the last good build':'Build failed · fix the error to start');else if(state.pages.length)status('live','Live · '+state.pages.length+' pages · sample data');else status('building','Building your preview…');if(state.revision!==revision&&state.pages.length){const nextSignature=JSON.stringify(state.pages);if(nextSignature!==signature){pages=state.pages;signature=nextSignature}const want=current||sessionStorage.getItem(base);current=pages.some(p=>p.path===want)?want:pages[0].path;revision=state.revision;frame.hidden=false;document.getElementById('empty').hidden=true;select(current,true)}}catch{status('failed','Disconnected · restart the preview command')}finally{setTimeout(update,1000)}}update();
</script></body></html>`
