{
const $=(s,e=document)=>e.querySelector(s),h=s=>String(s??'').replace(/[&<>"']/g,c=>'&#'+c.charCodeAt(0)+';');
const VAIHEET=['Pohjatyöt','Perustukset','Runko','Elementtiasennus','Vesikatto','Sisätyöt','Viimeistely'];
const ALIK=[['01_360_KUVAT','Sisätilojen 360-kuvat'],['02_360_VIDEOT','360-video asiakkaan ladattavaksi'],['03_DRONE360','Dronen 360-kuva, yksi kuva'],['04_DRONEKUVAT','Ilmakuvat'],['05_DRONEVIDEOT','Dronevideot'],['06_VALOKUVAT','Valokuvat'],['07_3D_MALLIT','3D-mallit'],['08_FPV_VIDEOT','FPV-video'],['09_360_PIHA','Ulkona maasta otetut 360-kuvat'],['10_HEROVIDEO','Etusivun herovideo, yksi video']];
const YT=/^https:\/\/(?:www\.|m\.)?(?:youtube\.com\/(?:watch\?(?:[^#]*&)?v=|shorts\/|live\/|embed\/)|youtu\.be\/)[\w-]{11}(?:$|[?&/#])/;
const tyhjat=()=>({vaihe:'',valmius:0,saa:'',kierros:'',kansi:'',video:'',fpv:'',avaus:'nykyinen',avausVideo:'',avausAlku:0,alku360:0,sumennus:false});
const paikallinen=()=>{const d=new Date();return d.getFullYear()+'-'+String(d.getMonth()+1).padStart(2,'0')+'-'+String(d.getDate()).padStart(2,'0')};
let T,tyo={},S={n:'kerta',askel:0,pvm:paikallinen(),tark:null,t:tyhjat(),virhe:'',paikka:'',liita:null},ajastin,tallennus=Promise.resolve();
const pvm=s=>s.split('-').map(Number).reverse().join('.');
const vko=s=>{const t=new Date(s+'T00:00:00Z');t.setUTCDate(t.getUTCDate()+4-(t.getUTCDay()||7));return Math.ceil(((t-Date.UTC(t.getUTCFullYear(),0,1))/864e5+1)/7)};
const koko=b=>b>=1e9?(b/1e9).toFixed(1).replace('.',',')+' Gt':b>=1e6?Math.round(b/1e6)+' Mt':Math.ceil(b/1e3)+' kt';
const kan=id=>S.tark?.find(k=>k.id===id)?.tiedostot.filter(f=>f.kelpo)||[];
const osoite=(r,k,n)=>`/api/${r}?pvm=${S.pvm}&k=${encodeURIComponent(k)}&n=${encodeURIComponent(n)}`;
const aika=s=>Math.floor(s/60)+':'+String(Math.floor(s%60)).padStart(2,'0');
async function api(p,d){let r;try{r=await fetch('/api/'+p,d?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(d)}:{})}catch{throw Error('Ohjelma on sammunut. Avaa se uudelleen kaksoisnapsauttamalla.')}const j=await r.json().catch(()=>({virhe:'Ohjelma ei vastaa. Avaa se uudelleen.'}));if(!r.ok)throw Error(j.virhe);return j}
const ylos=()=>scrollTo(0,0);

function tunnusEhd(s){return s.toLowerCase().replace(/[äå]/g,'a').replace(/ö/g,'o').replace(/[^a-z0-9]+/g,'-').replace(/^-+|-+$/g,'').slice(0,40)}
function projektiNakyma(){
 const muut=T.projektit.length?`<h2>Projektit</h2><ul class="rivit">${T.projektit.map((p,i)=>`<li><div><h3>${h(p.nimi)}</h3><p class="s" style="overflow-wrap:anywhere">${h(p.polku)}${p.loytyy?'':', kansiota ei löydy'}</p></div>${p.polku===T.nyt?'<span class="s">Valittuna</span>':`<button class="t" data-a="vaihda" data-i="${i}" ${p.loytyy?'':'disabled'}>Valitse</button>`}</li>`).join('')}</ul>`:'';
 const P=T.projekti,tiedot=P?`<h1>${h(P.nimi)}</h1><p class="s" style="margin:8px 0 26px">Nämä tiedot näkyvät projektisivun alaosassa. Tyhjät kohdat jäävät pois. Tunnus on ${h(P.tunnus)}.</p>
 <form class="lomake" id="ptied"><div class="koko"><label for="p-nimi">Projektin nimi sivulla</label><input id="p-nimi" name="nimi" value="${h(P.nimi)}" required></div>
 <div><label for="p-til">Tilaaja</label><input id="p-til" name="tilaaja" value="${h(P.tilaaja)}"></div><div><label for="p-alk">Dokumentointi alkoi</label><input id="p-alk" name="alkoi" placeholder="12/2026" value="${h(P.alkoi)}"></div>
 <div><label for="p-vali">Kuvausväli</label><input id="p-vali" name="vali" placeholder="Kaksi viikkoa" value="${h(P.vali)}"></div><div><label for="p-sis">Sisältö</label><input id="p-sis" name="sisalto" placeholder="Ilmakuvat, 360-kuvat, videot" value="${h(P.sisalto)}"></div>
 <div class="koko"><label for="p-kuv">Kuvaus</label><textarea id="p-kuv" name="kuvaus" rows="3">${h(P.kuvaus)}</textarea></div><div class="koko jatka" style="margin:0"><button class="p">Tallenna</button><span class="s" id="tall" role="status"></span></div></form>`:'<h1>Aloitetaan projektista</h1><p class="l" style="margin-top:12px">Ohjelma tekee projektin kansiot Maciin. Myöhemmin samat kansiot käytetään joka kuvauskerralla.</p>';
 return tiedot+muut+`<h2>${T.projektit.length?'Lisää projekti':'Uusi projekti'}</h2>${lisaa()}`}
function lisaa(){
 if(S.liita)return `<p class="l">Kansiossa ei ole vielä ohjelman tietoja. Vahvista nimi ja tunnus. Kansiosta ei poisteta eikä siirretä mitään, puuttuvat kansiot vain lisätään.</p><p class="s" style="overflow-wrap:anywhere;margin:6px 0 18px">${h(S.liita.polku)}</p>${nimet(S.liita.nimi)}<div class="jatka"><button class="p" data-a="liita">Ota kansio käyttöön</button><button class="t" data-a="peru">Peruuta</button></div>`;
 return `${nimet('Raisionlahden koulu',T.projektit.length?'':'raisionlahti')}
 <div style="margin-top:22px"><span class="lab">Mihin projektikansio tehdään</span><div class="napit"><button class="t" data-a="paikka">Valitse paikka</button><span class="s" style="overflow-wrap:anywhere">${h(S.paikka||'Ei valittu')}</span></div></div>
 <div class="jatka"><button class="p" data-a="uusi" ${S.paikka?'':'disabled'}>Tee projektin kansiot</button><button class="t" data-a="avaa">Minulla on jo projektikansio</button></div>`}
const nimet=(n,t)=>{n=S.nimi??(T.projektit.length&&!S.liita?'':n);return `<div class="lomake"><div><label for="u-nimi">Projektin nimi</label><input id="u-nimi" value="${h(n)}" autocomplete="off"></div><div><label for="u-tun">Tunnus sivun osoitteessa</label><input id="u-tun" value="${h(S.tunnus??(/^Raisionlah/i.test(n)?'raisionlahti':t||tunnusEhd(n)))}" autocomplete="off" spellcheck="false"><p class="s" style="margin-top:6px">Sama kuin Hetznerin kansion nimi. Tätä ei vaihdeta myöhemmin.</p></div></div>`};

const gb=b=>b?koko(b):'0 Mt';
function yhteysNakyma(){const H=T.hetzner||{};return `<h1>Yhteys Hetzneriin</h1><p class="l" style="margin:12px 0 26px">Käytä alitiliä, jonka kansio on projektit ja jolla on kirjoitusoikeus. Salasana tallentuu tämän Macin avainnippuun. Anna tiedot kerran kummallakin koneella.</p>
 <form class="lomake" id="hyht"><div><label for="y-os">Alitilin osoite</label><input id="y-os" name="Osoite" placeholder="u123456-sub3.your-storagebox.de" value="${h(H.osoite)}" autocomplete="off" spellcheck="false" required></div>
 <div><label for="y-sa">Salasana</label><input id="y-sa" name="Salasana" type="password" autocomplete="off" ${H.osoite?'placeholder="Jätä tyhjäksi, jos ei vaihdu"':'required'}></div>
 <div class="koko jatka" style="margin:0"><button class="p">Kokeile ja tallenna</button><span class="s" id="ytila" role="status">${H.osoite?'Yhteys on tallennettu.':''}</span></div></form>
 <p class="s" style="margin-top:22px">Kokeilu tekee Hetzneriin pienen testitiedoston ja poistaa sen heti.</p>`}
function lahetysOsio(){const L=T.lahetys,o=tyo.laji==='laheta',k=T.hetzner?.osoite;
 return `<h2>Lähetä sivulle</h2>${o&&tyo.loppui==='virhe'?`<p class="varo" role="alert">${h(tyo.virhe)}</p>`:o&&tyo.loppui==='keskeytetty'?'<p class="varo">Lähetys keskeytettiin. Jo lähetetyt tiedostot ovat tallessa, ja lähetys jatkuu samasta kohdasta.</p>':o&&tyo.loppui==='valmis'?'<p class="varo" role="status">Kaikki on perillä, ja viikko näkyy projektisivulla.</p>':''}
 <p class="l">${L.kpl?`Lähettämättä on ${L.kpl} tiedostoa, ${gb(L.koko)}. Viikko aukeaa asiakkaalle vasta, kun kaikki on perillä.`:'Kaikki tiedostot on lähetetty. Lähetä uudelleen, jos muutit tekstejä tai piilotit viikon.'}${L.aika?` Viimeksi lähetetty ${h(L.aika)}.`:''}</p>
 <div class="jatka">${k?`<button class="p" data-a="laheta">${L.kpl||!L.aika?'Lähetä sivulle':'Lähetä muutokset'}</button>`:'<button class="p" data-a="yhteys">Yhdistä Hetzneriin</button>'}</div>`}
const vaiheet=()=>`<div class="vaiheet">${['Kansiot','Aineisto','Tiedot','Esikatselu'].map((o,i)=>`<button data-a="askel" data-i="${i}" class="${i===S.askel?'on':i<S.askel?'ok':''}" ${i<S.askel&&!tyo.kay?'':'disabled'} ${i===S.askel?'aria-current="step"':''}>${o}</button>`).join('')}</div>`;
const onKansiot=()=>T.kansiot?.includes(S.pvm);
function kansiot(){const nimi=S.pvm.replace(/-/g,'_');
 return `<div style="max-width:320px"><label for="pvm">Kuvauspäivä</label><input type="date" id="pvm" value="${h(S.pvm)}"></div>
 ${!S.pvm?'':!onKansiot()?`<p style="margin-top:18px">Viikko ${vko(S.pvm)}. Ohjelma tekee kansion ${nimi} ja sen alikansiot.</p><div class="jatka"><button class="p" data-a="luo">Luo kansiot</button></div>`:
 `<h2>Kansiot ovat valmiina</h2><p class="l">Vie muokatut ja sumennetut tiedostot kansion 02_JULKAISTAVAT alikansioihin. Tiedostojen nimillä ei ole väliä. Jätä tyhjäksi ne, joita ei kuvattu.</p>
 <div class="puu"><p>${h(T.projekti.nimi)}</p><p style="padding-left:1.3em">01_ALKUPERAISET / ${nimi}<small>Kameran tiedostot talteen</small></p><p style="padding-left:1.3em">02_JULKAISTAVAT / ${nimi}</p><ul>${ALIK.map(a=>`<li>${a[0]}<small>${a[1]}</small></li>`).join('')}</ul></div>
 <div class="jatka"><button class="p" data-a="tarkista">Tiedostot ovat paikoillaan, tarkista</button><button class="t" data-a="finder">Avaa Finderissa</button></div><p class="s" style="margin-top:14px">Voit sulkea ohjelman ja jatkaa myöhemmin tästä.</p>`}
 ${T.kansiot?.length?`<h2>Kuvauspäivät</h2><div class="napit">${T.kansiot.map(d=>`<button class="t" data-a="pvm" data-d="${d}" aria-pressed="${d===S.pvm}">${pvm(d)}</button>`).join('')}</div>`:''}`}
function aineisto(){const K=S.tark;if(!K)return '<p role="status">Tarkistetaan tiedostoja…</p>';const v=K.some(k=>k.virheet.length),n=K.reduce((a,k)=>a+k.tiedostot.filter(f=>f.kelpo).length,0),b=K.reduce((a,k)=>a+k.tiedostot.reduce((x,f)=>x+(f.kelpo?f.koko:0),0),0);
 return `<p>${pvm(S.pvm)}, viikko ${vko(S.pvm)}. ${n?`${n} tiedostoa, yhteensä ${koko(b)}.`:'Kansioissa ei ole vielä tiedostoja.'}</p>
 <ul class="kan" style="margin-top:22px">${K.map(k=>{const f=k.tiedostot.filter(x=>x.kelpo);return `<li><div class="r"><span>${h(k.nimi)}<small>${h(k.id)}</small></span><span>${f.length?f.length+' kpl':''}</span><span>${f.length?koko(f.reduce((a,x)=>a+x.koko,0)):''}</span><span class="${k.virheet.length?'v':f.length?'':'s'}">${k.virheet.length?'Korjaa':f.length?'Kunnossa':k.on?'Tyhjä':'Kansio puuttuu'}</span></div>${k.virheet.map(x=>`<p class="viesti v">${h(x)}</p>`).join('')}${k.huomiot.map(x=>`<p class="viesti s">${h(x)}</p>`).join('')}</li>`}).join('')}</ul>
 <div class="jatka"><button class="p" data-a="askel" data-i="2" ${n&&!v?'':'disabled'}>Jatka tietoihin</button><button class="t" data-a="tarkista">Tarkista uudelleen</button><button class="t" data-a="finder">Avaa Finderissa</button></div>`}
function tiedot(){const t=S.t,ilma=kan('04_DRONEKUVAT'),valo=kan('06_VALOKUVAT'),ku=[...ilma.map(f=>'04_DRONEKUVAT/'+f.nimi),...valo.map(f=>'06_VALOKUVAT/'+f.nimi)],pano=kan('03_DRONE360')[0],vid=kan('05_DRONEVIDEOT'),fpv=kan('08_FPV_VIDEOT'),hero=kan('10_HEROVIDEO')[0],av=hero?['10_HEROVIDEO/'+hero.nimi]:[...vid.map(f=>'05_DRONEVIDEOT/'+f.nimi),...fpv.map(f=>'08_FPV_VIDEOT/'+f.nimi)];
 if(!ku.includes(t.kansi))t.kansi=ku[0]||'';if(!av.includes(t.avausVideo)){t.avausVideo=av[0]||'';if(hero){t.avaus='uusi';pian()}t.avausAlku=0;if(t.avaus==='uusi'&&!av.length)t.avaus='nykyinen'}
 if(!vid.some(f=>f.nimi===t.video))t.video=vid[0]?.nimi||'';if(!fpv.some(f=>f.nimi===t.fpv))t.fpv=fpv[0]?.nimi||'';
 const valinta=(id,l,nyt)=>`<select id="${id}">${l.map(f=>`<option ${f===nyt?'selected':''}>${h(f)}</option>`).join('')}</select>`;
 return `<div class="lomake"><div><label for="vaihe">Työvaihe</label><input id="vaihe" list="vl" value="${h(t.vaihe)}" autocomplete="off"><datalist id="vl">${VAIHEET.map(v=>`<option value="${v}">`).join('')}</datalist></div><div><label for="saa">Sää</label><input id="saa" placeholder="−2 °C, pilvinen" value="${h(t.saa)}" autocomplete="off"></div>
 <div class="koko"><label for="valmius">Valmiusaste</label><div class="va"><b class="iso" id="vn">${t.valmius} %</b><input type="range" id="valmius" min="0" max="100" value="${t.valmius}"></div></div>
 ${ku.length?`<div class="koko"><span class="lab">Avauskuva</span><div class="kuvat">${ku.map((n,i)=>{const[k,...f]=n.split('/');return `<button data-a="kansi" data-v="${h(n)}" aria-pressed="${n===t.kansi}" aria-label="Kuva ${i+1}"><img loading="lazy" src="${h(osoite('pikku',k,f.join('/')))}" alt=""></button>`}).join('')}</div></div>`:''}
 ${pano?`<div class="koko"><span class="lab">Mihin suuntaan 360-kuva avautuu</span><button class="pano" id="pano" aria-label="Avaussuunta, vaihda nuolinäppäimillä"><img src="${h(osoite('pikku','03_DRONE360',pano.nimi))}" alt=""><i style="left:${(t.alku360+180)/3.6}%"></i></button><p class="s" style="margin-top:8px">Napauta kohtaa, joka näkyy ensin keskellä.</p></div>`:''}
 ${vid.length>1?`<div><label for="video">Sivulla näkyvä dronevideo</label>${valinta('video',vid.map(f=>f.nimi),t.video)}<p class="s" style="margin-top:6px">Muut videot ovat ladattavissa.</p></div>`:''}${fpv.length>1?`<div><label for="fpv">Sivulla näkyvä FPV-video</label>${valinta('fpv',fpv.map(f=>f.nimi),t.fpv)}</div>`:''}
 <div class="koko av"><span class="lab">Etusivun taustavideo</span><div class="napit">${[['nykyinen','Pidä nykyinen'],['uusi',hero?'Käytä herovideota':'Tee uusi'],['ei','Ei videota']].map(x=>`<button class="t" data-a="avaus" data-v="${x[0]}" aria-pressed="${t.avaus===x[0]}" ${x[0]==='uusi'&&!av.length?'disabled':''}>${x[1]}</button>`).join('')}</div>
 ${t.avaus==='uusi'?`<div style="margin-top:16px">${av.length>1?`<label for="avausVideo">Video</label>${valinta('avausVideo',av,t.avausVideo)}`:''}<video id="avv" muted playsinline preload="metadata" src="${h(osoite('video',...(x=>[x[0],x.slice(1).join('/')])(t.avausVideo.split('/'))))}" style="margin-top:14px"></video>${hero?'<p class="s" style="margin-top:8px">Video näkyy etusivulla kokonaan ja ilman ääntä. Se ei mene asiakkaan ladattaviin tiedostoihin.</p>':`<label for="avausAlku" style="margin-top:12px">Kahdeksan sekunnin pätkä, <span id="avt">${aika(t.avausAlku)}–${aika(t.avausAlku+8)}</span></label><input type="range" id="avausAlku" min="0" max="${Math.max(60,t.avausAlku)}" step="0.5" value="${t.avausAlku}">`}</div>`:''}</div>
 <div class="koko"><label for="kierros">360-videon YouTube-linkki</label><input id="kierros" type="url" placeholder="https://youtu.be/…" value="${h(t.kierros)}" autocomplete="off"><p class="s" id="yth" style="margin-top:6px"></p></div>
 <label class="rasti koko" for="sumennus"><input type="checkbox" id="sumennus" ${t.sumennus?'checked':''}><span>Olen tarkistanut, että tunnistettavat ihmiset ja rekisterikilvet on sumennettu.</span></label></div>
 <div class="jatka"><button class="p" id="tee" data-a="tee">Tee sivuston versiot</button><span class="s" id="teh"></span></div>`}
function tila(){const b=$('#tee');if(!b)return;const t=S.t,yt=!t.kierros.trim()||YT.test(t.kierros.trim());$('#vn').textContent=t.valmius+' %';$('#yth').textContent=yt?'Voit jättää tyhjäksi ja lisätä linkin myöhemmin.':'Tämä ei näytä YouTube-linkiltä.';const p=!t.vaihe.trim()?'Täytä työvaihe.':!yt?'Korjaa YouTube-linkki.':!t.sumennus?'Vahvista sumennus.':'';b.disabled=!!p;$('#teh').textContent=p;const a=$('#avt');if(a)a.textContent=aika(t.avausAlku)+'–'+aika(t.avausAlku+8);const i=$('#pano i');if(i)i.style.left=(t.alku360+180)/3.6+'%'}
function valmis(){const o=tyo.pvm===S.pvm;
 if(tyo.kay&&tyo.laji==='laheta')return `<h2 style="margin-top:0">Lähetetään sivulle</h2><div class="pal" role="progressbar" aria-label="Eteneminen" aria-valuemin="0" aria-valuemax="100"><i id="pal"></i></div><p id="pt"></p><p class="s" style="margin-top:10px">Pidä kannettavan kansi auki ja levy kiinni. Jos yhteys katkeaa, lähetys jatkuu itse.</p><div class="jatka"><button class="t" data-a="seis">Keskeytä</button></div>`;
 if(tyo.kay)return `<h2 style="margin-top:0">Tehdään sivuston versioita</h2><div class="pal" role="progressbar" aria-label="Eteneminen" aria-valuemin="0" aria-valuemax="100"><i id="pal"></i></div><p id="pt"></p><p class="s" style="margin-top:10px">Voit tehdä muuta sillä aikaa. Pidä Mac hereillä. Videot vievät eniten aikaa.</p><div class="jatka"><button class="t" data-a="seis">Keskeytä</button></div>`;
 if(o&&tyo.laji!=='laheta'&&tyo.loppui==='virhe')return `<h2 style="margin-top:0">Työ ei valmistunut</h2><p class="varo">${h(tyo.virhe)}</p><div class="jatka"><button class="p" data-a="tee">Yritä uudelleen</button><button class="t" data-a="askel" data-i="2">Muuta tietoja</button></div>`;
 if(o&&tyo.laji!=='laheta'&&tyo.loppui==='keskeytetty')return `<h2 style="margin-top:0">Keskeytetty</h2><p>Aiemmin valmistunut esikatselu on ennallaan.</p><div class="jatka"><button class="p" data-a="tee">Aloita uudelleen</button><button class="t" data-a="askel" data-i="2">Muuta tietoja</button></div>`;
 return `<h2 style="margin-top:0">Näin asiakas näkee sivun</h2><p class="l">Tämä on oikea projektisivu, mutta se näkyy vain tällä koneella. Tarkista se ennen lähetystä.</p><div class="jatka" style="margin:18px 0"><a class="p" href="/esikatselu/" target="_blank">Avaa koko ikkunaan</a><button class="t" data-a="sivusto">Näytä valmiit tiedostot Finderissa</button><button class="t" data-a="askel" data-i="2">Muuta tietoja</button></div><iframe src="/esikatselu/" title="Projektisivun esikatselu"></iframe>${lahetysOsio()}`}
function lista(){const K=Object.entries(T.projekti.kerrat).sort((a,b)=>a[0]<b[0]?1:-1);
 return `<h1>Kuvauskerrat</h1>${tyo.kay?'<p class="varo">Työ on käynnissä. Voit tehdä muutoksia, kun se valmistuu.</p>':''}${K.length?`<ul class="rivit" style="margin-top:24px">${K.map(([d,k])=>`<li><div><h3>Viikko ${vko(d)}, ${pvm(d)}</h3><p class="s">${[k.vaihe,k.valmius+' %',k.valmis?'Versiot tehty '+k.valmis:'Kesken',k.piilo&&'Piilotettu'].filter(Boolean).map(h).join(', ')}</p></div><div class="napit"><button class="t" data-a="pvm" data-d="${d}">Avaa</button>${k.valmis?`<button class="t" data-a="piilo" data-d="${d}" data-v="${k.piilo?'':'1'}">${k.piilo?'Palauta':'Piilota'}</button>`:''}</div></li>`).join('')}</ul>`:'<p style="margin-top:14px">Yhtään kuvauskertaa ei ole vielä täytetty.</p>'}${!tyo.kay&&T.lahetys?.valmis?lahetysOsio():''}`}
function piirra(){if(!T.projekti)S.n='projekti';document.querySelectorAll('header button').forEach(b=>{b.setAttribute('aria-pressed',b.dataset.n===S.n);b.disabled=!T.projekti});$('#pn').textContent=T.projekti?.nimi||'Julkaisuohjelma';
 $('#m').innerHTML=(S.virhe?`<p class="varo" role="alert">${h(S.virhe)}</p>`:'')+(S.n==='projekti'?projektiNakyma():S.n==='lista'?lista():S.n==='yhteys'?yhteysNakyma():`<h1>Kuvauskerta</h1>${vaiheet()}`+[kansiot,aineisto,tiedot,valmis][S.askel]());
 tila();eteneminen();const v=$('#avv');if(v){v.onloadedmetadata=()=>{const s=$('#avausAlku');if(!s)return;s.max=Math.max(0,Math.floor(v.duration-8));s.value=S.t.avausAlku;v.currentTime=S.t.avausAlku}}}
function eteneminen(){const p=$('#pal');if(!p)return;const o=Math.round((tyo.osuus||0)*100);p.style.width=o+'%';p.parentElement.setAttribute('aria-valuenow',o);$('#pt').textContent=`${o} %, ${tyo.teksti}`}
function lataaKerta(){const k=T.projekti?.kerrat[S.pvm];S.tark=null;if(k)S.t=Object.fromEntries(Object.keys(tyhjat()).map(x=>[x,k[x]??tyhjat()[x]]));else{S.t=tyhjat();const ed=Object.keys(T.projekti?.kerrat||{}).filter(d=>d<S.pvm).sort().at(-1);if(ed){const e=T.projekti.kerrat[ed];Object.assign(S.t,{vaihe:e.vaihe,valmius:e.valmius,alku360:e.alku360})}}}
const talleta=()=>{clearTimeout(ajastin);const d={Pvm:S.pvm,Tiedot:{...S.t,kierros:S.t.kierros.trim()}};return tallennus=tallennus.catch(()=>{}).then(()=>api('tiedot',d))};
const pian=()=>{clearTimeout(ajastin);ajastin=setTimeout(()=>talleta().catch(e=>{S.virhe=e.message;piirra()}),500)};
async function tarkista(){S.askel=1;S.tark=null;piirra();ylos();S.tark=await api('tarkista',{Pvm:S.pvm})}
async function tee(a,d){
 switch(a){
  case'askel':S.askel=+d.i;if(S.askel===2&&!S.tark)S.tark=await api('tarkista',{Pvm:S.pvm});ylos();break;
  case'paikka':{S.nimi=$('#u-nimi').value;S.tunnus=$('#u-tun').value;const r=await api('valitse',{Tapa:'uusi'});if(r.polku)S.paikka=r.polku;break}
  case'uusi':T=await api('uusi',{Polku:S.paikka,Projekti:{nimi:$('#u-nimi').value,tunnus:$('#u-tun').value.trim()}});alkuun();break;
  case'avaa':{const r=await api('valitse',{Tapa:'avaa'});if(!r.polku)break;const v=await api('avaa',{Polku:r.polku});if(v.puuttuu){S.nimi=S.tunnus=undefined;S.liita={polku:r.polku,nimi:v.nimi}}else{T=v;alkuun()}break}
  case'liita':T=await api('avaa',{Polku:S.liita.polku,Projekti:{nimi:$('#u-nimi').value,tunnus:$('#u-tun').value.trim()}});alkuun();break;
  case'peru':S.liita=null;break;
  case'vaihda':T=await api('avaa',{Polku:T.projektit[+d.i].polku});alkuun();break;
  case'luo':T=await api('kansiot',{Pvm:S.pvm});break;
  case'pvm':S.pvm=d.d;S.n='kerta';S.askel=0;lataaKerta();ylos();break;
  case'finder':await api('finder',{Pvm:S.pvm});break;
  case'sivusto':await api('finder',{Kansio:'sivusto'});break;
  case'tarkista':await tarkista();break;
  case'kansi':S.t.kansi=d.v;pian();break;
  case'avaus':S.t.avaus=d.v;pian();break;
  case'tee':await talleta();await api('tee',{Pvm:S.pvm});tyo={kay:true,laji:'tee',pvm:S.pvm,osuus:0,teksti:'Aloitetaan'};S.askel=3;ylos();break;
  case'yhteys':S.n='yhteys';ylos();break;
  case'laheta':await api('laheta',{Pvm:S.pvm});tyo={kay:true,laji:'laheta',pvm:S.pvm,osuus:0,teksti:'Aloitetaan'};S.n='kerta';S.askel=3;ylos();break;
  case'seis':await api('keskeyta',{});break;
  case'piilo':T=await api('piilo',{Pvm:d.d,Piilo:!!d.v});break}
}
function alkuun(){S={...S,n:'kerta',askel:0,liita:null,paikka:'',nimi:undefined,tunnus:undefined};lataaKerta();ylos()}
let varattu=false;
document.addEventListener('click',async e=>{const p=e.target.closest('#pano');if(p&&e.detail){const r=p.getBoundingClientRect();S.t.alku360=Math.round((e.clientX-r.left)/r.width*360-180);tila();pian();return}
 const b=e.target.closest('button');if(!b||b.disabled||varattu)return;if(b.dataset.n){S.n=b.dataset.n;S.virhe='';try{T=await api('tila')}catch(x){S.virhe=x.message}piirra();ylos();return}
 if(!b.dataset.a)return;varattu=true;S.virhe='';const y=scrollY;try{await tee(b.dataset.a,b.dataset)}catch(x){S.virhe=x.message}varattu=false;const pid=scrollY===y;piirra();if(S.virhe)ylos();else if(pid)scrollTo(0,y)});
document.addEventListener('keydown',e=>{if(e.target.id==='pano'&&/^Arrow(Left|Right)$/.test(e.key)){S.t.alku360=((S.t.alku360+(e.key==='ArrowLeft'?-5:5)+540)%360)-180;tila();pian()}});
document.addEventListener('input',e=>{const x=e.target;if(x.id==='u-nimi'){$('#u-tun').value=/^Raisionlah/i.test(x.value)?'raisionlahti':tunnusEhd(x.value);S.nimi=x.value;S.tunnus=$('#u-tun').value;return}if(x.id==='u-tun'){S.tunnus=x.value;return}
 if(S.n!=='kerta'||S.askel!==2||!(x.id in S.t))return;S.t[x.id]=x.type==='checkbox'?x.checked:x.type==='range'?+x.value:x.value;if(x.id==='avausAlku')$('#avv').currentTime=+x.value;if(x.id==='avausVideo'){S.t.avausAlku=0;piirra()}tila();pian()});
document.addEventListener('change',e=>{if(e.target.id==='pvm'){if(!e.target.value)return;S.pvm=e.target.value;S.virhe='';lataaKerta();piirra()}});
document.addEventListener('submit',async e=>{e.preventDefault();S.virhe='';if(e.target.id==='hyht'){const d=Object.fromEntries(new FormData(e.target)),b=e.target.querySelector('button');b.disabled=true;$('#ytila').textContent='Kokeillaan yhteyttä…';try{const r=await api('yhdista',d);T=r.tila;piirra();$('#ytila').textContent=r.huomio||'Yhteys toimii ja on tallennettu.'}catch(x){b.disabled=false;$('#ytila').textContent=x.message}return}try{T=await api('projekti',{Projekti:Object.fromEntries(new FormData(e.target))});piirra();$('#tall').textContent='Tallennettu.'}catch(x){S.virhe=x.message;piirra();ylos()}});
const Y=new EventSource('/api/yhteys');Y.onmessage=async e=>{const u=JSON.parse(e.data),loppui=tyo.kay&&!u.kay;tyo=u;if(loppui){T=await api('tila').catch(()=>T);if(S.n==='kerta'&&S.askel===3)piirra()}else eteneminen()};
api('tila').then(t=>{T=t;tyo=t.tyo;if(tyo.kay){S.pvm=tyo.pvm;S.askel=3}else if(T.kansiot?.length)S.pvm=T.kansiot[0];lataaKerta();piirra()}).catch(e=>$('#m').innerHTML=`<p class="varo">${h(e.message)}</p>`);
}
