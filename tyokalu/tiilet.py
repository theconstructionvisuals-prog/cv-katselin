"""Tekee 2:1-panoraamasta Marzipanon tiilisarjan. Ei muuta alkuperaista. Sijainti- ja kameratiedot eivat siirry tiiliin.
Kaytto: tiilet.py panoraama.jpg uusi_kansio [laatu]"""
import sys,json
from pathlib import Path
import numpy as np, cv2
TIILI=1152
def tee(kuva,ulos,laatu=84):
    src=cv2.imdecode(np.fromfile(str(kuva),np.uint8),cv2.IMREAD_COLOR|cv2.IMREAD_IGNORE_ORIENTATION)
    H,W=src.shape[:2]
    if W!=2*H: raise SystemExit(f'Kuva ei ole 2:1-panoraama ({W}x{H})')
    # tahkon koko: 576 kerrottuna kahdella niin monta kertaa, ettei kuvan omaa tarkkuutta hukata
    koot=[576]
    while koot[-1]<W/np.pi*.94: koot.append(koot[-1]*2)
    src=cv2.copyMakeBorder(src,0,0,8,8,cv2.BORDER_WRAP); ulos=Path(ulos); n=t=0
    for f in 'fblrud':
        pohja=tahko(src,koot[-1],f,W)
        for z in range(len(koot)-1,-1,-1):
            k=koot[z]; im=pohja if k==koot[-1] else cv2.resize(pohja,(k,k),interpolation=cv2.INTER_AREA); s=min(TIILI,k)
            for y in range(k//s):
                for x in range(k//s):
                    p=ulos/str(z)/f/str(y); p.mkdir(parents=True,exist_ok=True); ok,b=cv2.imencode('.jpg',im[y*s:(y+1)*s,x*s:(x+1)*s],[cv2.IMWRITE_JPEG_QUALITY,laatu,cv2.IMWRITE_JPEG_OPTIMIZE,1]); (p/f'{x}.jpg').write_bytes(b.tobytes()); n+=1; t+=len(b)
    tasot=[{'size':k,'tileSize':min(TIILI,k)} for k in koot]; tasot[0]['fallbackOnly']=True
    return {'tasot':tasot,'leveys':W,'tiilia':n,'tavuja':t}
def tahko(src,n,f,W):
    # src:n reunoille on lisatty 8 pikselia vastakkaisesta reunasta, jottei saumaa nay
    H=src.shape[0]; a=((np.arange(n,dtype=np.float32)+.5)/n*2-1); u,v=np.meshgrid(a,a); o=np.ones_like(u)
    oik,ylos,eteen={'f':(u,-v,o),'r':(o,-v,-u),'b':(-u,-v,-o),'l':(-o,-v,u),'u':(u,o,v),'d':(u,-o,-v)}[f]
    lon=np.arctan2(oik,eteen); lat=np.arctan2(ylos,np.hypot(oik,eteen))
    x=(lon/(2*np.pi)+.5)*W-.5+8; y=(.5-lat/np.pi)*H-.5
    return cv2.remap(src,x.astype(np.float32),y.astype(np.float32),cv2.INTER_LANCZOS4,borderMode=cv2.BORDER_REPLICATE)
if __name__=='__main__': print(json.dumps(tee(sys.argv[1],sys.argv[2],int(sys.argv[3]) if len(sys.argv)>3 else 84)))
