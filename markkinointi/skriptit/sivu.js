(()=>{
const $=(s,e=document)=>e.querySelector(s),$$=(s,e=document)=>[...e.querySelectorAll(s)];
// avauskuvan vaiheet
const K=$$('.hero picture'),V=$$('.vaiheet button');let ajo;
const vaihe=n=>{K.forEach((k,i)=>{if(i<=n)$$('[data-s]',k).forEach(e=>{e[e.tagName=='IMG'?'src':'srcset']=e.dataset.s;e.removeAttribute('data-s')});k.classList.toggle('on',i===n)});V.forEach((v,i)=>{v.setAttribute('aria-pressed',i===n);v.classList.toggle('ohitettu',i<n)})};
V.forEach((v,i)=>v.onclick=()=>{clearInterval(ajo);vaihe(i)});
if(K.length&&!matchMedia('(prefers-reduced-motion:reduce)').matches){let n=0;ajo=setInterval(()=>{if(document.hidden)return;vaihe(++n);if(n===K.length-1)clearInterval(ajo)},2600)}
// neljä dokumentointitapaa
const T=$$('.tavat input'),tu=$('.tulos'),piilo=$('#f-tavat');
const tavat=()=>{const v=T.filter(t=>t.checked).map(t=>t.value),n=v.length;if(piilo)piilo.value=v.join(', ');if(!tu)return;
 tu.innerHTML=n<4?`Valittuna <b>${n}/4</b>. Voit valita vielä ${4-n}.`:n===4?'Valittuna <b>4/4</b>. Nämä sisältyvät kuukausihintaan. Pientaloissa neljäs on lisätapa, 100 € sis. alv kuvauskerralta.':`Neljä sisältyy hintaan, ja lisäksi valittuna on <b>${n-4} ${n===5?'lisätapa':'lisätapaa'}</b>. Lisätavan hinta on 120 € + alv kuvauskerralta. Pientaloissa hintaan sisältyy kolme, ja lisätapa maksaa 100 € sis. alv.`};
T.forEach(t=>t.onchange=tavat);if(T.length)tavat();
// 360-näyte
const P=$('.pano');if(P){let kats,tasainen=false,nak={};const B=$$('.hetket button');
 const hetki=async b=>{const id=b.dataset.k;B.forEach(x=>x.setAttribute('aria-pressed',x===b));
  if(!kats&&!tasainen){$('.avaa').textContent='Avataan…';try{await new Promise((ok,ei)=>{const s=document.createElement('script');s.src='/skriptit/marzipano.js';s.onload=ok;s.onerror=ei;document.head.append(s)});
   kats=new Marzipano.Viewer($('.n',P),{controls:{scrollZoom:false}})}catch(e){tasainen=true}}
  // laite ei näytä 360-kuvaa: vaihdetaan tavallinen kuva
  if(tasainen){$('img',P).src='/kuvat/360-'+id+'-2048.jpg';$('.avaa').hidden=true;return}
  const ed=kats.scene()&&kats.scene().view().parameters();
  if(!nak[id]){const w=new Marzipano.RectilinearView({yaw:-.35,pitch:.16,fov:1.25},Marzipano.RectilinearView.limit.traditional(2048,100*Math.PI/180));
   nak[id]=kats.createScene({source:Marzipano.ImageUrlSource.fromString('/kuvat/360/'+id+'/{z}/{f}/{y}/{x}.jpg'),geometry:new Marzipano.CubeGeometry([{tileSize:512,size:512},{tileSize:512,size:1024},{tileSize:512,size:2048}]),view:w,pinFirstLevel:true})}
  if(ed)nak[id].view().setParameters(ed);nak[id].switchTo({transitionDuration:700});$('.avaa').hidden=true;$('.n',P).setAttribute('tabindex','0')};
 $('.avaa').onclick=()=>hetki(B.find(b=>b.getAttribute('aria-pressed')==='true'));B.forEach(b=>b.onclick=()=>hetki(b))}
// lomake
const F=$('form');if(F){const q=new URLSearchParams(location.search).get('kohde');if(q==='pientalo')$('#f-tyyppi').value='Pientalo';
 const alku=Date.now();F.onsubmit=async e=>{e.preventDefault();const t=$('.tila',F),n=$('button',F);n.disabled=true;t.textContent='Lähetetään…';
 const d=new FormData(F);d.set('aika',Math.round((Date.now()-alku)/1000));
 try{const r=await fetch(F.action,{method:'POST',body:d,headers:{Accept:'application/json'}}),j=await r.json();t.textContent=j.viesti;if(j.ok)F.reset()}
 catch(x){t.textContent='Lähetys ei onnistunut. Lähetä viesti osoitteeseen info@constructionvisuals.fi.'}n.disabled=false}}
})();
