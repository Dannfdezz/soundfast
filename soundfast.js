(async function SoundFastMusic(){
 if(window.cmLoaded)return;
 window.cmLoaded=true;
 const wait=ms=>new Promise(r=>setTimeout(r,ms));
 const on=()=>localStorage.getItem('cm.filter')!=='off';
 const style=document.createElement('style');
 style.textContent='[data-testid="home-ad-card"],[data-testid="home-ads-container"],[data-testid="hpto-parent-container"],#leaderboard-ad-element,#view-billboard-ad,.main-leaderboardComponent-container,.sponsor-container,[data-testid="billboard-minimized"]{display:none!important}';
 if(on())document.head.append(style);
 let state='Esperando al reproductor';
 const done=new WeakSet();
 async function filter(){
  if(!on()){state='Desactivado';return}
  const managers=window.Spicetify?.Platform?.AdManagers;
  if(!managers){state='Filtro visual disponible · Audio sin confirmar';return}
  const audio=managers.audio;
  for(const entry of [audio,managers.inStreamApi,managers.billboard,managers.embeddedAd?.embeddedAdManager,managers.sponsoredPlaylist,managers.vto?.manager,managers.leaderboard]){
   if(!entry||done.has(entry))continue;
   const fn=entry.disable||entry.disableLeaderboard;
   if(typeof fn!=='function')continue;
   try{await fn.call(entry);done.add(entry)}catch{}
  }
  state=done.has(audio)?'Filtro de audio solicitado · Filtro visual activo':'Filtro visual activo · Audio sin confirmar';
 }
 filter();
 for(const ms of [600,1800,4500,10000,22000])setTimeout(filter,ms);
 for(let i=0;i<240&&!window.Spicetify?.Topbar?.Button;i++)await wait(250);
 const S=window.Spicetify;
 if(!S?.Topbar?.Button)return;
 function apply(){
  document.body.classList.toggle('cm-dense',localStorage.getItem('cm.dense')==='yes');
  document.documentElement.style.setProperty('--cm',localStorage.getItem('cm.accent')||'#1ed760');
 }
 apply();
 const eq=async()=>{
  if(document.querySelector('#cm-nav'))S.PopupModal.hide();
  S.Platform.History.push('/preferences');
  for(let i=0;i<30;i++){
   await wait(120);
   const target=Array.from(document.querySelectorAll('main h2,main h3,main label,main span,main button,main div')).find(e=>e.childElementCount<2&&/^(ecualizador|equalizer|equaliser)$/i.test(e.textContent.trim()));
   if(target){target.scrollIntoView({block:'center',behavior:'smooth'});return}
  }
  S.showNotification('Busca Ecualizador en los ajustes de reproducción.');
 };
 const panel=()=>{
  const root=document.createElement('div');
  root.innerHTML='<p style="color:var(--cm);font-size:13px;font-weight:bold">BIBLIOTECA</p><div id="cm-nav"></div><p style="margin:15px 0 6px">Apariencia</p><div class="colors"></div><p style="margin:18px 0 6px">Publicidad</p><p class="status" style="font-size:13px;opacity:.8"></p><div class="actions"></div>';
  root.querySelector('.status').textContent=state;
  const nav=root.querySelector('#cm-nav');
  function button(label,fn,box=nav){
   const b=document.createElement('button');b.textContent=label;b.onclick=fn;
   if(box!==nav)b.style.cssText='padding:8px 13px;border-radius:20px;background:#273248;color:#fff;border:0;margin:4px;cursor:pointer';
   box.append(b);return b
  }
  for(const [name,path] of [['Inicio','/'],['Buscar','/search'],['Me gusta','/collection/tracks'],['Cola','/queue']])button(name,()=>{S.PopupModal.hide();const q=document.querySelector('[data-testid=control-button-queue]');if(path==='/queue'&&q){if(q.getAttribute('aria-checked')!=='true')q.click()}else S.Platform.History.push(path)});
  button('Ecualizador',eq);
  const colors=root.querySelector('.colors');
  for(const [name,color] of [['Menta','#1ed760'],['Lavanda','#bcabff'],['Coral','#ff9e95'],['Hielo','#8cdaff']])button(name,()=>{localStorage.setItem('cm.accent',color);apply()},colors).style.color=color;
  button('Color de la carátula',()=>{localStorage.setItem('sf.tint',localStorage.getItem('sf.tint')==='off'?'on':'off');updateCover()},colors);
  button('Ajustes de Spotify',()=>{S.PopupModal.hide();S.Platform.History.push('/preferences')},colors);
  button('Alternar modo compacto',()=>{localStorage.setItem('cm.dense',document.body.classList.contains('cm-dense')?'no':'yes');apply()},colors);
  button(on()?'Desactivar filtro y recargar':'Activar filtro y recargar',()=>{localStorage.setItem('cm.filter',on()?'off':'on');location.reload()},root.querySelector('.actions'));
  S.PopupModal.display({title:'SoundFast',content:root});
 };
 const icon='<svg viewBox="0 0 24 24" fill="currentColor" width="18" height="18"><path d="M1 9h3v6H1zM6 4h3v16H6zM11 1h3v22h-3zM16 6h3v12h-3zM21 9h3v6h-3z"/></svg>';
 const btn=new S.Topbar.Button('SoundFast','<svg viewBox="0 0 24 24" width="18" height="18" fill="currentColor"><path d="M2 5h20v2H2zM2 11h20v2H2zM2 17h20v2H2z"/></svg>',panel);
 const label=document.createElement('span');label.id='cm-label';label.textContent='SOUNDFAST';label.onclick=panel;
 const logo=document.createElement('img');logo.src='data:image/webp;base64,'+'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';label.prepend(logo);
 const updateCover=async()=>{
  const uri=S.Player?.data?.item?.uri;
  if(localStorage.getItem('sf.tint')==='off'||!uri){document.documentElement.style.removeProperty('--sf-cover');return}
  try{const c=await S.colorExtractor(uri);if(uri===S.Player?.data?.item?.uri&&c?.DARK_VIBRANT)document.documentElement.style.setProperty('--sf-cover',c.DARK_VIBRANT)}catch{}
 };
 updateCover();S.Player?.addEventListener?.('songchange',updateCover);
 const links=()=>{
  const left=document.querySelector('.Root__nav-bar');
  if(!left||left.querySelector('#sf-links'))return;
  const items=document.createElement('div');items.id='sf-links';
  for(const [text,route] of [['⌂   Inicio','/'],['⌕   Buscar','/search']]){
   const link=document.createElement('button');link.textContent=text;link.onclick=()=>S.Platform.History.push(route);items.append(link)
  }
  left.prepend(items)
 };
 links();S.Platform?.History?.listen?.(links);
 new S.Topbar.Button('Ecualizador',icon,eq);
 
 for(let i=0;i<40&&!btn.element?.parentElement;i++)await wait(200);
 btn.element?.after(label);
 if(S.Menu?.Item)new S.Menu.Item('SoundFast',false,panel).register();
 if(S.Player?.addEventListener)S.Player.addEventListener('songchange',filter);
})();
