"""Tekee projektisivusta asiakasversion: poistaa mallin painikkeet, esimerkit ja niiden koodin. Käyttö: siivoa.py sivu.html ulos.html"""
import re,sys
s=open(sys.argv[1],encoding='utf-8').read()
s=re.sub(r'<!--MALLI-->.*?<!--/MALLI-->','',s,flags=re.S)
s=re.sub(r'/\*MALLI\*/.*?/\*/MALLI\*/\n?','',s,flags=re.S)
s=s.replace('<span id="pn">Malliprojekti</span>','<span id="pn"></span>')
s=re.sub(r'<meta name="claude:[^>]*>\n?','',s)
for sana in('MALLI','kaksiVuotta','alkuvaihe','esimerkkitied','Malliprojekti'):
    if sana in s: raise SystemExit('Asiakasversioon jäi mallin osa: '+sana)
open(sys.argv[2],'w',encoding='utf-8').write(s)
