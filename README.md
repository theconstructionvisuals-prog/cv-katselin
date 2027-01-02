# cv-katselin

Construction Visualsin yhteinen kohdekatselin. Yksi koodi kaikille projekteille.

**Repo on julkinen. Tänne ei viedä asiakkaiden aineistoa, tunnuksia tai avaimia.** Kansiossa `aineisto/` on vain testi- ja demoaineistoa.

## Osoite

| Parametri | Esimerkki | Merkitys |
| --- | --- | --- |
| `projekti` | `testikoulu` | Projektin tunnus |
| `kerta` | `2027-05-14` | Kuvauspäivä, tyhjänä uusin |
| `piste` | `k1-p03` | Kamerapiste (valinnainen) |
| `nakyma` | `aikajana` | Vain drone-aikajana ilman pohjakuvaa (valinnainen) |
| `upotus` | `1` | Piilottaa logon, kun katselin on sivustolla |
| `yla` | `56` | Tyhjä tila yläreunassa pikseleinä sivuston valikolle |

## Sisältö

- `index.html` – katselin
- `logo.png`, `kuvake.png`, `jakokuva.png` – Construction Visualsin logo eri kokoina
- `marzipano.js` – Marzipano 0.10.2 (Google, Apache 2.0)
- `aineisto/<projekti>/projekti.json` – kerrokset, kamerapisteet ja kuvauskerrat
- `tyokalu/julkaise.py` – kokeiluversio: tekee katselukopiot ja projekti.json-tiedoston kansiorakenteesta

## Haarat

- `kehitys` – kehitystyö
- `main` – muutokset vain omistajan hyväksynnällä

## Suojattu projektisivu

`palvelin/` on PHP-ohjelma, joka tarkistaa projektin salasanan ja välittää tiedostot Hetzner Storage Boxista. Sivu on `sivu.html` (sama tiedosto toimii klikattavana mallina). Vanha katselin `index.html` on vain julkista demoa varten.

- Paketti: `tyokalu/kokoa_palvelin.sh paketti.zip`, päivitys ilman asetuksia: `tyokalu/kokoa_palvelin.sh paketti.zip paivitys`
- Hetznerin kansiot projektia kohti: `katselu/` (projekti.json, kuvat, pano, sisa, pohjat, tiilet, video) ja `aineisto/` (asiakkaan ladattavat tiedostot)
- `projekti.json` / `tiedostot`: jokaisella tiedostolla `lataus` (polku), `koko` ja `crc`. Zip-paketti kootaan niistä lennossa.
- `sisatilat.kerrokset`: rakennuksen kerros tai asemakartta. Asemakartalla on `"tyyppi":"ulko"`, ja sen pisteet nimetään `u-p01`. Painikkeen nimi on Sisältä, Pihalta tai Kartalta sen mukaan, mistä on kuvia.
- Videot annetaan enintään 4 Mt:n paloina, jotta Storage Boxin yhteydet (enintään 10) vapautuvat nopeasti.
- Julkinen osa: `katselu/julkinen.json` sisältää salasanatta näkyvät viikot ja luettelon sallituista tiedostoista. Se toimii vain, kun projekti on `asetukset.php` / `julkiset` -luettelossa. Palvelin tarkistaa jokaisen tiedoston luettelosta. Sisätilat, pohjakuvat ja ladattavat tiedostot eivät voi olla julkisia.
- Asiakkaan oma domain: `asetukset.php` / `domainit` yhdistää domainin projektiin. Projekti aukeaa domainin juuresta, eikä muita projekteja voi avata sen kautta. Ilman riviä sivu toimii osoitteessa `/<tunnus>/`.
- Asetukset täytetään vasta palvelimella tiedostoon `asetukset.php`. Täytettyä tiedostoa ei koskaan viedä tähän repoon.
- Fontti Archivo: SIL Open Font License, `archivo-LICENSE.txt`

## Julkaisuohjelma (Mac)

`julkaisuohjelma/` on Go-ohjelma, jonka käyttöliittymä aukeaa selaimeen. Se tekee projektin ja kuvauskerran kansiot, tarkistaa aineiston ja kokoaa kansioon `03_SIVUSTO` Hetznerin kansiot `katselu/` ja `aineisto/`. Lähdetiedostoja vain luetaan. Projektin tiedot ovat tiedostossa `00_PROJEKTI/julkaisu.json`.

- Paketti: `julkaisuohjelma/kokoa.sh ulos.zip ffmpeg rcodesign`, testit: `go test .`
- Lähetys: `laheta.go` vie kansion `03_SIVUSTO` Storage Boxiin WebDAVilla. Alitilin kansio on `projektit`, ja sillä on kirjoitusoikeus. Salasana on Macin avainnipussa. `projekti.json` lähtee viimeisenä. Kirjanpito lähetetyistä on tiedostossa `00_PROJEKTI/lahetys.json`, joten lähetystä voi jatkaa toisella koneella.
- Puuttuu: pohjakuvan pisteet
