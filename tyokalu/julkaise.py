"""Lukee projektikansion ja tekee siita katselukopiot + projekti.json. Ei koskaan kirjoita lahdekansioon."""
import sys,re,json,hashlib,shutil
from pathlib import Path
from PIL import Image
Image.MAX_IMAGE_PIXELS=None
lahde,ulos=Path(sys.argv[1]).resolve(),Path(sys.argv[2]).resolve()
if ulos==lahde or lahde in ulos.parents: sys.exit('Julkaisukansio ei saa olla lahdekansion sisalla')
koot=[int(k) for k in sys.argv[3].split(',')] if len(sys.argv)>3 else [2048,4096,8000]
pk=lahde/'00_PROJEKTI'; perus=json.loads((pk/'projekti.json').read_text()); pist=json.loads((pk/'pisteet.json').read_text())
tid=perus['tunnus']; assert re.fullmatch(r'[a-z0-9-]{3,40}',tid),'virheellinen tunnus'
kohde=ulos/tid; kohde.mkdir(parents=True,exist_ok=True); huom=[]
LAJIT={'01_360_KUVAT':'360','03_DRONE360':'360','04_DRONEKUVAT':'dronekuvat','05_DRONEVIDEOT':'dronevideot','06_VALOKUVAT':'valokuvat','07_3D_MALLIT':'3d'}
kerrokset=[]
nimet={}
for f in sorted((pk/'pohjakuvat').glob('*')):
    m=re.fullmatch(r'(K\d+)_(.+)\.(svg|png|jpg)',f.name)
    if not m: huom.append(f'Pohjakuvan nimi ei kelpaa: {f.name}'); continue
    nimet[m[1].lower()]=(m[2],f,m[3])
for k,v in {**{k:{} for k in nimet},**perus.get('kerrokset',{})}.items():
    o={'id':k,'nimi':nimet[k][0] if k in nimet else v['nimi'],'pohjakuva':None}
    if k in nimet:
        n,f,e=nimet[k]; (kohde/'pohjat').mkdir(exist_ok=True); shutil.copyfile(f,kohde/f'pohjat/{k}.{e}'); o['pohjakuva']=f'pohjat/{k}.{e}'
        if e=='svg': w,h=map(float,re.search(r'viewBox="0 0 ([\d.]+) ([\d.]+)"',f.read_text()).groups())
        else: w,h=Image.open(f).size
        o['suhde']=round(w/h,4)
    if 'leveysM' in v: o['leveysM']=v['leveysM']
    if 'jarjestys' in v: o['_j']=v['jarjestys']
    kerrokset.append(o)
kerrokset.sort(key=lambda o:(o.pop('_j',99),o['id']))
kid={k['id'] for k in kerrokset}; pid={p['id'] for p in pist}
for p in pist:
    if p['kerros'] not in kid: huom.append(f"Pisteen {p['id']} kerros puuttuu")
nahty={}; kerrat=[]
for d in sorted(lahde.glob('20[0-9][0-9]/*')):
    m=re.fullmatch(r'(\d{4})_(\d\d)_(\d\d)',d.name)
    if not m: huom.append(f'Kuvauskerran kansio ei kelpaa: {d.name}'); continue
    ker='-'.join(m.groups()); lis=json.loads((d/'kerta.json').read_text()) if (d/'kerta.json').exists() else {}
    kuvat={}; muut={}
    for kansio,laji in LAJIT.items():
        for f in sorted((d/kansio).glob('*')) if (d/kansio).exists() else []:
            if f.name.startswith('.'): continue
            if laji!='360': muut.setdefault(laji,[]).append(f.name); continue
            p=f.stem.split('_')[0].lower()
            if p not in pid: huom.append(f'{ker}: {f.name} – tuntematon kamerapiste'); continue
            h=hashlib.sha1(f.read_bytes()).hexdigest()
            if h in nahty: huom.append(f'{ker}: {f.name} on sama tiedosto kuin {nahty[h]}')
            nahty[h]=f'{ker}/{f.name}'
            im=Image.open(f).convert('RGB')
            if im.width!=2*im.height: huom.append(f'{ker}: {f.name} ei ole 2:1-panoraama'); continue
            (kohde/ker/'360').mkdir(parents=True,exist_ok=True); t={}
            for k in koot:
                k=min(k,im.width)
                if str(k) in t: continue
                q=f'{ker}/360/{p}_{k}.jpg'; (im if k==im.width else im.resize((k,k//2),Image.LANCZOS)).save(kohde/q,quality=82 if k<=4096 else 74,progressive=True,optimize=True); t[str(k)]=q
            s0=lis.get('suunnat',{}).get(p,lis.get('suunnat',{}).get('*',0)); sm=im.resize((1440,720)); dx=round(s0/360*1440)
            r=Image.new('RGB',(1440,720)); r.paste(sm,(dx,0)); r.paste(sm,(dx-1440,0)); r.paste(sm,(dx+1440,0)) if dx<0 else None
            pi=f'{ker}/360/{p}_pieni.jpg'; r.crop((560,250,880,450)).save(kohde/pi,quality=78)
            s=lis.get('suunnat',{}).get(p,lis.get('suunnat',{}).get('*')); kuvat[p]={'koot':t,'pieni':pi,**({'suunta':s} if s is not None else {})}
    osiot=([{'tyyppi':'360','kuvat':kuvat}] if kuvat else [])
    kerrat.append({'id':ker,**({'vaihe':lis['vaihe']} if 'vaihe' in lis else {}),'osiot':osiot})
    for l,t in muut.items(): huom.append(f'{ker}: {l} {len(t)} kpl loytyi, julkaisu ei viela kaytossa')
j={'versio':1,'projekti':{k:perus[k] for k in('tunnus','nimi','paikka','nakyvyys') if k in perus},'kerrokset':kerrokset,'pisteet':pist,'kerrat':kerrat}
(kohde/'projekti.json').write_text(json.dumps(j,ensure_ascii=False,indent=1))
print(tid,len(kerrat),'kuvauskertaa,',sum(len(o['kuvat']) for k in kerrat for o in k['osiot']),'360-kuvaa'); [print(' HUOM',h) for h in huom]
