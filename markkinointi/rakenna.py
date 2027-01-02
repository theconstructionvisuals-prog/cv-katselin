#!/usr/bin/env python3
"""Kokoaa sivut: python3 rakenna.py. Yhteiset osat ja tekstit ovat tässä tiedostossa."""
import pathlib
O=pathlib.Path(__file__).parent; D='https://constructionvisuals.fi'
def sivu(nimi,ots,kuvaus,sis,js=False):
    polku='' if nimi=='index' else nimi; n=lambda p:' aria-current="page"' if p==nimi else ''
    (O/f'{nimi}.html').write_text(f'''<!doctype html>
<html lang="fi"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{ots}</title><meta name="description" content="{kuvaus}">{'<meta name="robots" content="noindex">' if nimi=='404' else f'<link rel="canonical" href="{D}/{polku}">'}
<meta property="og:type" content="website"><meta property="og:locale" content="fi_FI"><meta property="og:title" content="{ots}"><meta property="og:description" content="{kuvaus}"><meta property="og:image" content="{D}/kuvat/jako.jpg">
<meta name="theme-color" content="#eef0ef"><link rel="icon" href="/kuvake.png"><link rel="preload" href="/archivo.woff2" as="font" type="font/woff2" crossorigin><link rel="stylesheet" href="/tyyli.css">{'<script src="/skriptit/sivu.js" defer></script>' if js else ''}</head><body>
<a class="ohi" href="#sisalto">Siirry sisältöön</a>
<header><div class="k"><a class="m" href="/" aria-label="Construction Visuals, etusivu"><img src="/logo.png" alt="" width="42" height="44"><span>Construction Visuals</span></a>
<nav aria-label="Päävalikko"><a href="/#palvelu">Palvelu</a><a href="/hinnoittelu"{n('hinnoittelu')}>Hinnat</a><a href="/#yhteys">Yhteys</a></nav></div></header>
<main id="sisalto">{sis}</main>
<footer><div class="k"><div><img src="/logo.png" alt="" width="60" height="63"><p>Construction Visuals (Sunnyrocks)<br>Y-tunnus 1475983-5<br>© 2027</p></div>
<ul><li><a href="mailto:info@constructionvisuals.fi">info@constructionvisuals.fi</a></li><li><a href="tel:+358409526036">+358 40 9526036</a></li><li><a href="https://www.instagram.com/constructionvisuals" rel="noopener">Instagram</a></li></ul>
<ul><li><a href="/hinnoittelu">Hinnat</a></li><li><a href="/sopimusehdot">Sopimusehdot</a></li><li><a href="/tietosuoja">Tietosuoja</a></li></ul></div></footer>
</body></html>''',encoding='utf-8')

V=['Maatyöt','Perustukset','Runko','Julkisivu']
def kuva(i):
    s='srcset' if i==0 else 'data-s'; t='src' if i==0 else 'data-s'
    return f'<picture{" class=on" if i==0 else ""}><source media="(max-width:860px)" {s}="/kuvat/vaihe{i}m.webp"><img {t}="/kuvat/vaihe{i}.webp" alt="{"Pienoismalli työmaasta, joka rakentuu vaihe vaiheelta" if i==0 else ""}"></picture>'
TAVAT=[('Ilmakuvat','Koko työmaa samoista kuvakulmista, vaihe vaiheelta.',1),('Dronevideo','Hankkeen eteneminen ilmasta.',1),('360-kuvat','Katso ympärillesi ja vertaa päiviä keskenään.',1),('360-video','Kierros tiloissa ja ympäristössä.',0),('FPV-kierros','Mukaansatempaava lento lähellä kohdetta, kun olosuhteet sallivat.',0),('3D-malli','Käännä ja lähennä työmaata selaimessa.',0),('Sisä- ja ulkokuvat','Tilat, julkisivut, työvaiheet ja yksityiskohdat.',0)]
HETKET=[('pilvi','Pilvinen päivä'),('puoli','Pilviä ja aurinkoa'),('aurinko','Kirkas päivä'),('ilta','Auringonlasku'),('yo','Yö')]
KERRAT=[('12.5.2027','Viikko 19'),('28.4.2027','Viikko 17'),('14.4.2027','Viikko 15'),('31.3.2027','Viikko 13')]
KANSIOT=[('Ilmakuvat','24 kuvaa'),('Dronevideo','1 video'),('360-kuvat','12 kuvaa'),('3D-malli','1 malli')]
NUOLI='<svg viewBox="0 0 20 20" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.5"><path d="M10 2v11m-5-4.5 5 5 5-5M3 18h14"/></svg>'
etu=f'''
<section class="hero"><div>{''.join(map(kuva,range(4)))}</div>
<div class="k t"><h1>Näe, miten se rakentuu.</h1><p class="ing">Kuvaamme rakennushankkeen säännöllisesti ja kokoamme kaiken yhdelle selkeälle sivulle.</p>
<div class="napit"><a class="nappi" href="#yhteys">Pyydä tarjous</a><a class="nappi ohut" href="#esimerkki">Katso esimerkki</a></div></div>
<div class="vaiheet"><div class="k"><small>Havainnekuva, keksitty kohde</small><div class="r" role="group" aria-label="Hankkeen vaihe">{''.join(f'<button type="button" aria-pressed="{"true" if i==0 else "false"}">{v}</button>' for i,v in enumerate(V))}</div></div></div></section>

<section class="osio" id="palvelu"><div class="k kaksi"><div><h2>Neljä tapaa nähdä työmaa, joka kerta.</h2><p class="ing h" style="margin-top:22px">Jokaisella kuvauskerralla valitaan neljä dokumentointitapaa hankkeen vaiheen mukaan. Maatöissä painottuvat ilmakuvat, sisävalmistuksessa 360-kuvat ja videot.</p><p class="ing" style="margin-top:16px">Kokeile, mitkä neljä sopisivat hankkeeseesi. Pientaloissa tapoja on kolme.</p></div>
<div><div class="tavat" role="group" aria-label="Dokumentointitavat">{''.join(f'<label><input type="checkbox" value="{a}"{" checked" if c else ""}><b>{a}</b><span>{b}</span></label>' for a,b,c in TAVAT)}</div><p class="tulos" aria-live="polite">Neljä tapaa sisältyy kuukausihintaan.</p></div></div></section>

<section class="osio pap" id="esimerkki"><div class="k"><div class="kaksi" style="align-items:end;margin-bottom:clamp(32px,4vw,56px)"><h2>Sama paikka, eri hetki.</h2><p class="ing h">Kuvaamme samoista pisteistä joka kerta. Käännä kuvaa ja vaihda hetkeä: katselusuunta pysyy, joten muutoksen näkee heti.</p></div></div>
<div class="k"><div class="hetket" role="group" aria-label="Kuvaushetki">{''.join(f'<button type="button" data-k="{a}" aria-pressed="{"true" if a=="aurinko" else "false"}">{b}</button>' for a,b in HETKET)}</div>
<div class="pano"><img src="/kuvat/360-esi.webp" alt="Ilmakuva maisemasta, jossa näkyy tie, rakennuksia, metsää ja merenlahti" loading="lazy"><div class="n" aria-label="360-kuva, käännä vetämällä tai nuolinäppäimillä"></div><button class="nappi avaa" type="button">Avaa 360-kuva</button></div>
<p class="h" style="margin-top:14px">Näyte omista 360-ilmakuvistamme. Asiakkaan hankkeessa hetkien tilalla ovat kuvauspäivät.</p></div></section>

<section class="osio tumma" id="aineisto"><div class="k"><div class="kaksi"><h2>Koko hanke yhdessä paikassa.</h2><p class="ing">Aineisto on aina käsilläsi selaimessa, järjestettynä kuvauspäivän ja tyypin mukaan. Valitse päivä, katso kuvat ja lataa tarvitsemasi.</p></div>
<figure><div class="ikkuna" role="img" aria-label="Esimerkki projektisivun tiedostonäkymästä: vasemmalla kuvauspäivät, oikealla valitun päivän aineisto tyypeittäin ja latauspainikkeet"><div class="ik-yla"><b>Esimerkkikoulu</b><span>Tiedostot</span></div><div class="ik-ala"><ul class="ik-pvt">{''.join(f'<li{" class=on" if i==0 else ""}><b>{a}</b><span>{b}</span></li>' for i,(a,b) in enumerate(KERRAT))}</ul><div class="ik-sis"><div class="ik-ots"><b>12.5.2027</b><span class="ik-lataa">Lataa paketti {NUOLI}</span></div><ul>{''.join(f'<li><b>{a}</b><span>{b}</span>{NUOLI}</li>' for a,b in KANSIOT)}</ul></div></div></div><figcaption>Havainnekuva, keksitty kohde</figcaption></figure>
<div class="kolme"><div><h3>Järjestyksessä</h3><p>Jokainen kuvauskerta on omassa kansiossaan ja aineisto tyypeittäin.</p></div><div><h3>Ladattavissa</h3><p>Lataat tiedostot yksitellen tai pakettina omaan käyttöösi.</p></div><div><h3>Ei asennettavaa</h3><p>Sivu aukeaa selaimessa, myös lukituilla työkoneilla.</p></div></div></div></section>

<section class="osio"><div class="k"><h2>Yksi aineisto, kaksi käyttöä.</h2><div class="parit"><div><h3>Hankkeen vetäjälle</h3><p>Jokainen vaihe on tallessa, silloinkin kun se on jo peitetty. Kun myöhemmin kysytään, miltä työmaa näytti, vastaus löytyy päivämäärällä.</p></div><div><h3>Viestinnälle</h3><p>Valmiita kuvia ja videoita tiedotteisiin, someen ja hankesivulle. Osan sivusta voi avata myös yleisölle, jos tilaaja niin haluaa.</p></div></div></div></section>

<section class="osio pap"><div class="k"><h2>Näin se toimii.</h2><ol class="askeleet"><li><h3>Sovimme kohteen ja kuvausrytmin</h3><p>Kerran kuussa, kahden viikon välein tai viikoittain.</p></li><li><h3>Me kuvaamme ja käsittelemme</h3><p>Et tarvitse laitteita, ohjelmia tai koulutusta.</p></li><li><h3>Sivu päivittyy jokaisen kuvauksen jälkeen</h3><p>Avaat sen selaimella ja salasanalla.</p></li><li><h3>Lopuksi saat aineiston itsellesi</h3><p>Sivun ylläpitoa voi halutessasi jatkaa.</p></li></ol></div></section>

<section class="osio"><div class="k kaksi"><h2>Hyvin suojattu.</h2><div><ul class="lista"><li><h3>Suojattu salasanalla</h3><p class="h">Tilaaja päättää, avataanko osa sivusta julkiseksi.</p></li><li><h3>Ihmiset ja naapurit huomioidaan</h3><p class="h">Sumennamme tunnistettavat ihmiset ja rekisterikilvet ennen julkaisua.</p></li></ul><p class="huom" style="margin-top:32px">Palvelu on visuaalista dokumentointia. Se täydentää työmaan valvontaa mutta ei korvaa sitä eikä sisällä mittauksia tai teknisiä tarkastuksia.</p></div></div></section>

<section class="osio pap"><div class="k kaksi"><div><h2>Selkeä kuukausihinta.</h2><p class="ing h" style="margin:22px 0 28px">Dokumentointitavat, käsittely ja oma projektisivusto samaan hintaan.</p><a class="nappi ohut" href="/hinnoittelu">Katso kaikki hinnat</a></div>
<table><thead><tr><th scope="col">Kerran kuussa</th><th scope="col">Hinta</th></tr></thead><tbody><tr><td>Laajat ja julkiset hankkeet</td><td class="e"><small>alkaen</small> 590 €/kk<br><small>alv 0 % (740,45 € sis. alv)</small></td></tr><tr><td>Pientalot</td><td class="e">390 €/kk<br><small>sis. alv</small></td></tr></tbody></table></div></section>

<section class="osio" id="yhteys"><div class="k kaksi"><div><h2>Kerro hankkeestasi.</h2><p class="ing h" style="margin-top:22px">Ehdotamme sopivaa kuvausrytmiä ja teemme tarjouksen.</p><div class="yht"><a href="mailto:info@constructionvisuals.fi">info@constructionvisuals.fi</a><a href="tel:+358409526036">+358 40 9526036</a></div></div>
<form action="/laheta.php" method="post"><div><label for="f-nimi">Nimi</label><input id="f-nimi" name="nimi" required maxlength="100" autocomplete="name"></div><div><label for="f-sp">Sähköposti</label><input id="f-sp" name="sahkoposti" type="email" required maxlength="150" autocomplete="email"></div>
<div><label for="f-puh">Puhelin (vapaaehtoinen)</label><input id="f-puh" name="puhelin" type="tel" maxlength="40" autocomplete="tel"></div><div><label for="f-paikka">Paikkakunta</label><input id="f-paikka" name="paikka" maxlength="100"></div>
<div><label for="f-tyyppi">Kohde</label><select id="f-tyyppi" name="tyyppi"><option>Julkinen hanke</option><option>Rakennusliike tai muu laaja hanke</option><option>Pientalo</option></select></div><div><label for="f-rytmi">Kuvausrytmi</label><select id="f-rytmi" name="rytmi"><option>En tiedä vielä</option><option>Kerran kuussa</option><option>Kahden viikon välein</option><option>Viikoittain</option></select></div>
<div class="l"><label for="f-viesti">Viesti</label><textarea id="f-viesti" name="viesti" required maxlength="4000"></textarea></div><div class="ansa" aria-hidden="true"><label>Jätä tyhjäksi <input name="verkkosivu" tabindex="-1" autocomplete="off"></label></div><input type="hidden" id="f-tavat" name="tavat">
<div class="l"><button class="nappi" type="submit">Lähetä</button><p class="h" style="margin-top:16px">Käytämme tietojasi vain yhteydenottoon vastaamiseen. <a href="/tietosuoja">Tietosuojaseloste</a></p></div><p class="tila l" role="status"></p></form></div></section>'''
sivu('index','Construction Visuals | Rakennushankkeen visuaalinen dokumentointi','Kuvaamme rakennushankkeen säännöllisesti ja kokoamme ilmakuvat, videot, 360-kuvat ja 3D-mallit yhdelle selkeälle sivulle.',etu,True)

def taulu(o,r):return f'<table><thead><tr><th scope="col">Kuvausrytmi</th><th scope="col">{o}</th></tr></thead><tbody>'+''.join(f'<tr><td>{a}</td><td class="e">{b}</td></tr>' for a,b in r)+'</tbody></table>'
al=lambda x,v:f'<small>alkaen</small> {x} €/kk<br><small>{v} € sis. alv</small>'
hin=f'''<section class="pap sivu"><div class="k"><h1>Hinnat</h1><p class="ing h">Kuukausihinta riippuu siitä, kuinka usein kuvaamme. Jokaiseen kuvauskertaan sisältyy neljä dokumentointitapaa, pientaloissa kolme.</p></div></section>
<section class="osio"><div class="k kaksi" style="row-gap:88px;grid-template-columns:repeat(auto-fit,minmax(min(100%,420px),1fr))"><div><h2 style="font-size:clamp(28px,2.7vw,40px);margin-bottom:22px">Julkiset hankkeet, rakennusliikkeet ja laajat kohteet</h2>{taulu('Hinta, alv 0 %',[('Kerran kuussa',al('590','740,45')),('Kahden viikon välein',al('890','1&nbsp;116,95')),('Viikoittain',al('1&nbsp;490','1&nbsp;869,95'))])}<p class="h" style="margin:18px 0 26px">Arvonlisävero on 25,5 %. Lopullinen hinta riippuu kohteen koosta ja kuvausalueesta.</p><a class="nappi" href="/#yhteys">Pyydä tarjous</a></div>
<div><h2 style="font-size:clamp(28px,2.7vw,40px);margin-bottom:22px">Pientalot</h2>{taulu('Hinta, sis. alv 25,5 %',[('Kerran kuussa','390 €/kk'),('Kahden viikon välein','690 €/kk'),('Viikoittain','1&nbsp;190 €/kk')])}<p class="h" style="margin:18px 0 26px">Rakennat omaa kotia? Saat talteen myös sen, mikä jää seinien sisään.</p><a class="nappi" href="/?kohde=pientalo#yhteys">Kysy pientalosta</a></div></div></section>
<section class="osio pap"><div class="k kaksi"><h2>Hintaan sisältyy</h2><ul class="lista"><li>Neljä dokumentointitapaa jokaisella kuvauskerralla, pientaloissa kolme</li><li>Aineiston käsittely ja sumennukset</li><li>Salasanalla suojattu projektisivusto ja oma domain</li><li>Tallennustila ja tiedostojen lataus</li></ul></div></section>
<section class="osio"><div class="k kaksi"><h2>Lisäpalvelut</h2><ul class="lista hin"><li><span>Ylimääräinen dokumentointitapa kuvauskerralla</span><span>120 € + alv<br>pientalot 100 € sis. alv</span></li><li><span>Ylimääräinen kuvauskerta</span><span>sovitaan</span></li><li><span>Julkinen hankesivu yleisölle</span><span>sovitaan</span></li><li><span>Projektisivuston ylläpito sopimuksen jälkeen</span><span>59 €/kk + alv</span></li></ul></div></section>
<section class="osio pap"><div class="k kaksi"><h2>Ehdot lyhyesti</h2><div><ul class="lista"><li>Sopimus on voimassa vähintään kolme kuukautta. Sen jälkeen irtisanomisaika on yksi kuukausi.</li><li>Pientaloissa matkakulut sisältyvät 30 kilometriin asti Naantalista, ylittävä osa 0,53 €/km. Laajoissa hankkeissa ne sovitaan kohteen mukaan.</li><li>Sivu pysyy auki 30 päivää sopimuksen päättymisestä, jotta ehdit ladata aineiston.</li></ul><p style="margin-top:24px"><a href="/sopimusehdot">Lue sopimusehdot</a></p></div></div></section>'''
sivu('hinnoittelu','Hinnat | Construction Visuals','Rakennushankkeen visuaalinen dokumentointi kuukausihinnalla. Laajat hankkeet alkaen 590 €/kk alv 0 %, pientalot 390 €/kk sis. alv.',hin)

def teksti(l):
    u='';li=[]
    def t():
        nonlocal li;r='<ul>'+''.join(f'<li>{x}</li>' for x in li)+'</ul>' if li else '';li=[];return r
    for r in l.strip().split('\n'):
        r=r.strip()
        if r.startswith('- '):li.append(r[2:]);continue
        u+=t()
        if r:u+=f'<h2>{r[2:]}</h2>' if r.startswith('# ') else f'<p>{r}</p>'
    return u+t()
def asia(n,o,k,ing,l):sivu(n,f'{o} | Construction Visuals',k,f'<section class="pap sivu"><div class="k"><h1>{o}</h1><p class="ing h">{ing}</p></div></section><section class="sivu" style="padding-top:8px"><div class="k"><div class="teksti">{teksti(l)}</div></div></section>')
asia('sopimusehdot','Sopimusehdot','Construction Visualsin dokumentointipalvelun sopimusehdot.','Ehdot koskevat kaikkia kuvaussopimuksia. Kohde, kuvausrytmi ja hinta kirjataan sopimuksen palveluliitteeseen. Päivitetty 2.1.2027.','''
# 1. Sopijapuolet ja kohde
Palveluntarjoaja on Sunnyrocks (Construction Visuals -palvelu), Y-tunnus 1475983-5. Tilaaja, yhteyshenkilö ja kohde kirjataan sopimukseen. Kuvausalue ja käytännön järjestelyt sovitaan ennen ensimmäistä kuvauskertaa.
# 2. Palvelun sisältö
Palveluntarjoaja dokumentoi rakennushankkeen visuaalisesti ja julkaisee aineiston projektisivustolla. Kuvausrytmi ja hinta ovat palveluliitteessä.
Jokaisella kuvauskerralla valitaan neljä (4) dokumentointitapaa, pientaloissa kolme (3), seuraavista:
- Ilmakuvat
- Dronevideo
- 360°-kuvat
- 360°-video
- FPV-kierros
- 3D-malli
- Sisä- ja ulkokuvat maasta
Tavat valitaan hankkeen vaiheen ja Tilaajan tarpeiden mukaan, ja ne voivat vaihtua kerrasta toiseen. Jos Tilaaja ei esitä toiveita, Palveluntarjoaja valitsee tavat.
Määrä tarkoittaa valittuja dokumentointitapoja, ei yhtä monta erillistä täysimittaista tuotantoa. 3D-malli vaatii soveltuvan kuva-aineiston ja voi muodostua useamman kuvauskerran aineistosta.
# 3. Lisätavat ja lisäkuvaukset
Sisältyvien tapojen lisäksi tilatuista dokumentointitavoista veloitetaan lisäkorvaus, jonka hinta on palveluliitteessä. Lisäkorvaus on tapaa ja kuvauskertaa kohti.
Lisätavoista ja ylimääräisistä kuvauskerroista sovitaan kirjallisesti etukäteen. Sähköposti riittää. Ilman sopimista lisäkorvausta ei veloiteta.
# 4. Mitä palvelu ei ole
Palvelu on visuaalista dokumentointia. Se ei ole työmaavalvontaa, laadunvarmistusta eikä rakennustekninen tarkastus, eikä se korvaa työmaan virallista dokumentointia. 3D-malli on visuaalinen esitys, ei mittausaineisto eikä BIM-malli.
# 5. Projektisivusto ja aineiston tallennus
Hankkeelle tehdään omalla selaimella toimiva projektisivusto, jolta aineisto on katsottavissa ja ladattavissa. Sivusto on salasanalla suojattu. Tilaaja päättää, kenelle salasana annetaan, ja se vaihdetaan Tilaajan pyynnöstä.
Osa sivustosta voidaan avata julkiseksi vain Tilaajan kirjallisella luvalla. Sisätilojen kuvia, pohjakuvia ja ladattavia tiedostoja ei julkaista julkisessa osassa.
Projektisivusto, tallennustila ja tavanomainen tekninen ylläpito sisältyvät kuukausihintaan.
# 6. Hinta ja laskutus
Kuukausihinta sisältää sovitut kuvauskerrat, kohdan 2 mukaiset dokumentointitavat, aineiston käsittelyn ja projektisivuston. Matkakulut ovat palveluliitteessä.
Palvelu laskutetaan kuukausittain jälkikäteen. Maksuehto on 14 päivää netto, ja viivästyskorko on korkolain mukainen.
Hintaa voidaan tarkistaa vähimmäisajan jälkeen ilmoittamalla siitä kirjallisesti kaksi kuukautta etukäteen. Tilaaja voi irtisanoa sopimuksen ennen muutoksen voimaantuloa.
# 7. Kesto ja irtisanominen
Sopimus on voimassa toistaiseksi. Vähimmäisaika on kolme (3) kuukautta aloituspäivästä. Sen jälkeen kumpikin voi irtisanoa sopimuksen kirjallisesti yhden (1) kuukauden irtisanomisajalla.
Osapuoli voi purkaa sopimuksen, jos toinen rikkoo sitä olennaisesti eikä korjaa asiaa 14 päivän kuluessa kirjallisesta huomautuksesta.
# 8. Käyttöoikeudet
Tilaaja saa maksettuun aineistoon pysyvän käyttöoikeuden. Tilaaja saa tallentaa, muokata, jakaa ja julkaista aineistoa omassa toiminnassaan, hankkeen dokumentoinnissa, viestinnässä ja markkinoinnissa sekä luovuttaa sitä hankkeen muille osapuolille.
Tekijänoikeudet ja valokuvaajan oikeudet säilyvät Palveluntarjoajalla. Myös sivuston rakenne, ohjelmisto ja työmenetelmät ovat Palveluntarjoajan.
Palveluntarjoaja saa käyttää aineistoa referenssinä ja markkinoinnissaan vain Tilaajan kirjallisella hyväksynnällä.
Aineisto toimitetaan yleisissä kuva- ja videomuodoissa. RAW-tiedostot ja muokattavat projektitiedostot eivät sisälly toimitukseen.
# 9. Työmaan turvallisuus ja olosuhteet
Tilaaja antaa turvallisuusohjeet ja perehdytyksen, huolehtii turvallisesta pääsystä kuvausalueille ja ilmoittaa, mitä ei saa kuvata.
Palveluntarjoaja noudattaa ilmailumääräyksiä ja turvallisuusohjeita. Jos sää, lentorajoitus tai työmaan tilanne estää kuvauksen, sovitaan korvaavasta ajankohdasta tai dokumentointitavasta.
# 10. Tietosuoja ja luottamuksellisuus
Tarkoituksena ei ole kuvata henkilöitä tunnistettavasti. Palveluntarjoaja poistaa tai sumentaa tunnistettavat henkilöt ja rekisterikilvet ennen julkaisua, kun se on kohtuudella mahdollista. Naapurikiinteistöjä ei kuvata tarkoituksella.
Ei-julkinen aineisto on luottamuksellista. Sitä luovutetaan hankkeen ulkopuolelle vain Tilaajan hyväksynnällä tai lain sitä vaatiessa.
Jos Palveluntarjoaja käsittelee henkilötietoja Tilaajan lukuun, siitä sovitaan erillisessä liitteessä, jossa nimetään myös alihankkijat.
# 11. Sopimuksen päättyminen ja ylläpito
Tilaajalla on 30 vuorokautta aikaa ladata aineisto sopimuksen päättymisestä. Sen jälkeen Palveluntarjoaja voi sulkea sivuston ja poistaa aineiston.
Sivuston ylläpitoa voi jatkaa hintaan 59 € kuukaudessa + alv. Ylläpito ei sisällä uusia kuvauksia, ja sen voi irtisanoa yhden kuukauden irtisanomisajalla.
# 12. Vastuu ja ylivoimainen este
Palveluntarjoaja ei vastaa työmaan aikataulusta, rakennusteknisistä ratkaisuista eikä viivästyksistä, jotka johtuvat säästä, viranomaisrajoituksista tai muista sen vaikutusmahdollisuuksien ulkopuolisista syistä.
Palveluntarjoaja vastaa välittömistä vahingoista enintään vahinkoa edeltäneiden 12 kuukauden palvelumaksujen määrään. Rajoitus ei koske tahallisesti tai törkeällä huolimattomuudella aiheutettua vahinkoa eikä tilanteita, joissa pakottava laki estää sen.
Kumpikaan ei vastaa ylivoimaisesta esteestä johtuvasta viivästyksestä. Esteestä ilmoitetaan viipymättä.
# 13. Sopimuksen siirtäminen
Palveluntarjoaja saa siirtää sopimuksen perustamalleen yhtiölle, joka jatkaa samaa toimintaa. Siirrosta ilmoitetaan kirjallisesti. Muuten siirtäminen vaatii toisen osapuolen suostumuksen.
# 14. Kuluttaja tilaajana
Jos Tilaaja on kuluttaja, pakottavat kuluttajansuojalainsäädännön säännökset menevät näiden ehtojen edelle. Etämyynnissä kuluttajalla on 14 päivän peruuttamisoikeus, ja erimielisyyden voi viedä kuluttajariitalautakuntaan.
# 15. Laki ja erimielisyydet
Sopimukseen sovelletaan Suomen lakia. Erimielisyydet pyritään ratkaisemaan ensisijaisesti neuvottelemalla.'''.replace('omalla selaimella toimiva','oma selaimella toimiva'))
asia('tietosuoja','Tietosuoja','Miten Construction Visuals käsittelee sivuston kautta saatuja henkilötietoja.','Keräämme vain tiedot, jotka itse lähetät. Sivustolla ei ole evästeitä, kävijäseurantaa eikä mainoksia. Päivitetty 2.1.2027.','''
# Rekisterinpitäjä
Sunnyrocks (Construction Visuals), Y-tunnus 1475983-5
<a href="mailto:info@constructionvisuals.fi">info@constructionvisuals.fi</a>, +358 40 9526036
# Mitä tietoja käsittelemme
- Yhteydenottolomakkeen tiedot: nimi, sähköposti, puhelinnumero, paikkakunta, hankkeen tiedot ja viesti
- Palvelimen tekniset lokitiedot, kuten IP-osoite ja sivupyynnön aika
# Miksi ja millä perusteella
Lomakkeen tietoja käytetään yhteydenottoon vastaamiseen ja tarjouksen tekemiseen. Peruste on sopimusta edeltävät toimet pyynnöstäsi tai oikeutettu etumme hoitaa asiakasyhteyksiä. Lokitietoja käytetään sivuston turvallisuuteen ja vikojen selvittämiseen oikeutetun edun perusteella.
# Kuka tietoja käsittelee
Sivusto ja sähköposti ovat Hostingerin palvelimilla, ja Hostinger käsittelee tietoja lukuumme. Emme myy tietoja emmekä luovuta niitä markkinointiin. Jos palveluntarjoaja siirtää tietoja EU- ja ETA-alueen ulkopuolelle, siirrossa käytetään tietosuoja-asetuksen mukaisia suojatoimia.
# Kuinka kauan säilytämme
Yhteydenotot säilytetään enintään 12 kuukautta, ellei niistä synny asiakassuhdetta. Asiakassuhteen tiedot säilytetään sopimuksen ja kirjanpitolain vaatiman ajan.
# Oikeutesi
Voit pyytää tietosi nähtäväksi, korjattavaksi tai poistettavaksi, pyytää käsittelyn rajoittamista tai vastustaa käsittelyä. Lähetä pyyntö osoitteeseen info@constructionvisuals.fi. Voit myös tehdä valituksen tietosuojavaltuutetulle: <a href="https://tietosuoja.fi">tietosuoja.fi</a>.
# Kuvaukset työmailla
Emme pyri kuvaamaan henkilöitä tunnistettavasti. Sumennamme tunnistettavat ihmiset ja rekisterikilvet ennen julkaisua, kun se on kohtuudella mahdollista. Jos tunnistat itsesi aineistosta, ota yhteyttä.''')
sivu('404','Sivua ei löytynyt | Construction Visuals','Sivua ei löytynyt.','<section class="pap sivu" style="min-height:64svh"><div class="k"><h1>Tätä ei ole vielä rakennettu.</h1><p class="ing h">Etsimääsi sivua ei löytynyt.</p><p style="margin-top:28px"><a class="nappi" href="/">Etusivulle</a></p></div></section>')
(O/'robots.txt').write_text(f'User-agent: *\nAllow: /\nSitemap: {D}/sitemap.xml\n')
(O/'sitemap.xml').write_text('<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">'+''.join(f'<url><loc>{D}/{p}</loc></url>' for p in('','hinnoittelu','sopimusehdot','tietosuoja'))+'</urlset>')
