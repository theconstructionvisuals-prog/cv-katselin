package main

// Lähetys Hetzner Storage Boxiin (WebDAV). Lähettää vain kansion 03_SIVUSTO sisältöä. projekti.json lähtee viimeisenä,
// joten uusi viikko aukeaa sivulla vasta, kun kaikki sen tiedostot ovat perillä.

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type yhteystieto struct {
	Osoite string `json:"osoite"`
	Tunnus string `json:"tunnus"`
}
type lahetetyt struct {
	Aika string            `json:"aika"`   // viimeksi kokonaan perillä
	Tunn string            `json:"tunnus"` // alitili, jolle kirjanpito kuuluu
	Tied map[string]string `json:"tiedostot"`
}

var osoiteMuoto = regexp.MustCompile(`^u\d+-sub\d+\.your-storagebox\.de$`)
var paivaPolussa = regexp.MustCompile(`20\d\d-\d\d-\d\d`)

const JULKINENJSON = "katselu/julkinen.json"
const AVAINNIPPU = "Construction Visuals Hetzner"

func hetznerPolku() string             { return filepath.Join(tukikansio(), "hetzner.json") }
func lahetysPolku(juuri string) string { return filepath.Join(juuri, "00_PROJEKTI", "lahetys.json") }
func lueYhteys() (y yhteystieto) {
	if b, err := os.ReadFile(hetznerPolku()); err == nil {
		json.Unmarshal(b, &y)
	}
	return
}
func lueLahetetyt(juuri string) (l lahetetyt) {
	if b, err := os.ReadFile(lahetysPolku(juuri)); err == nil {
		json.Unmarshal(b, &l)
	}
	if l.Tied == nil {
		l.Tied = map[string]string{}
	}
	return
}

// ---- Salasana on Macin avainnipussa, ei asetuksissa eikä projektin levyllä.
func avainnippuun(tunnus, sala string) error {
	if runtime.GOOS != "darwin" {
		return errors.New("avainnippu on vain Macissa")
	}
	k := exec.Command("/usr/bin/security", "-i")
	// Syöte menee putkea pitkin, jottei salasana näy käynnissä olevien ohjelmien luettelossa.
	k.Stdin = strings.NewReader(fmt.Sprintf("add-generic-password -U -a %s -s \"%s\" -X %s\n", tunnus, AVAINNIPPU, hex.EncodeToString([]byte(sala))))
	k.Run()
	if s, err := avainnipusta(tunnus); err != nil || s != sala {
		return errors.New("tallennus avainnippuun ei onnistunut")
	}
	return nil
}
func avainnipusta(tunnus string) (string, error) {
	if s := os.Getenv("CV_SALASANA"); s != "" {
		return s, nil
	}
	if runtime.GOOS != "darwin" {
		return "", errors.New("ei avainnippua")
	}
	b, err := exec.Command("/usr/bin/security", "find-generic-password", "-a", tunnus, "-s", AVAINNIPPU, "-w").Output()
	return strings.TrimSuffix(string(b), "\n"), err
}

// ---- WebDAV
type dav struct {
	juuri, tunnus, sala string
	h                   *http.Client
}
type davVirhe struct{ koodi int }

func (v davVirhe) Error() string {
	switch v.koodi {
	case 401:
		return "Hetzner ei hyväksynyt tunnusta tai salasanaa."
	case 403:
		return "Alitilillä ei ole kirjoitusoikeutta. Poista Hetznerissä alitililtä vain luku -rajoitus."
	case 507:
		return "Hetznerin tallennustila on täynnä."
	}
	return fmt.Sprintf("Hetzner vastasi virheellä %d.", v.koodi)
}

func uusiDav(y yhteystieto, sala string) *dav {
	j := "https://" + y.Osoite
	if k := os.Getenv("CV_HETZNER"); k != "" {
		j = k
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout, t.MaxConnsPerHost = 2*time.Minute, 4
	return &dav{j, y.Tunnus, sala, &http.Client{Transport: t, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (d *dav) pyyda(c context.Context, tapa, rel string, b io.Reader, koko int64, ots ...string) (int, http.Header, []byte, error) {
	var os []string
	for _, x := range strings.Split(rel, "/") {
		os = append(os, url.PathEscape(x))
	}
	r, err := http.NewRequestWithContext(c, tapa, d.juuri+"/"+strings.Join(os, "/"), b)
	if err != nil {
		return 0, nil, nil, err
	}
	if b != nil {
		r.ContentLength = koko
		if koko == 0 {
			r.Body = http.NoBody
		}
	}
	r.SetBasicAuth(d.tunnus, d.sala)
	for i := 0; i+1 < len(ots); i += 2 {
		r.Header.Set(ots[i], ots[i+1])
	}
	v, err := d.h.Do(r)
	if err != nil {
		return 0, nil, nil, err
	}
	defer v.Body.Close()
	s, _ := io.ReadAll(io.LimitReader(v.Body, 4<<20))
	return v.StatusCode, v.Header, s, nil
}

// Koko perillä, tai -1 jos tiedostoa ei ole.
func (d *dav) koko(c context.Context, rel string) (int64, error) {
	var os []string
	for _, x := range strings.Split(rel, "/") {
		os = append(os, url.PathEscape(x))
	}
	r, err := http.NewRequestWithContext(c, "HEAD", d.juuri+"/"+strings.Join(os, "/"), nil)
	if err != nil {
		return 0, err
	}
	r.SetBasicAuth(d.tunnus, d.sala)
	r.Header.Set("Accept-Encoding", "identity")
	v, err := d.h.Do(r)
	if err != nil {
		return 0, err
	}
	v.Body.Close()
	if v.StatusCode == 404 {
		return -1, nil
	}
	if v.StatusCode != 200 {
		return 0, davVirhe{v.StatusCode}
	}
	return v.ContentLength, nil
}

// Yhteyden katketessa ja ruuhkassa yritetään uudelleen. Väärä salasana tai puuttuva oikeus pysäyttää heti.
var TAUOT = []time.Duration{2 * time.Second, 5 * time.Second, 15 * time.Second, 30 * time.Second, time.Minute, 2 * time.Minute, 4 * time.Minute}

func sitkeasti(c context.Context, odotus func(bool), f func() error) error {
	for i := 0; ; i++ {
		err := f()
		if err == nil || c.Err() != nil {
			return errors.Join(c.Err(), err)
		}
		var d davVirhe
		if errors.As(err, &d) && d.koodi < 500 && d.koodi != 408 && d.koodi != 423 && d.koodi != 429 || errors.As(err, &d) && d.koodi == 507 || errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if i == len(TAUOT) {
			if errors.As(err, &d) {
				return err
			}
			return errors.New("Yhteys Hetzneriin katkesi, eikä se palautunut. Jo lähetetyt tiedostot ovat tallessa. Jatka painamalla Lähetä uudelleen.")
		}
		odotus(true)
		select {
		case <-c.Done():
			return c.Err()
		case <-time.After(TAUOT[i]):
		}
		odotus(false)
	}
}

// Syy säilyy tarkistuksia varten, mutta ei näy viestissä.
type hiljaa struct{ e error }

func (h hiljaa) Error() string { return "" }
func (h hiljaa) Unwrap() error { return h.e }

type laskuri struct {
	r  io.Reader
	ed func(int)
}

func (l laskuri) Read(b []byte) (int, error) { n, e := l.r.Read(b); l.ed(n); return n, e }

func (d *dav) laheta(c context.Context, paikka, rel string, ed func(int64)) error {
	c, seis := context.WithCancel(c)
	defer seis()
	f, err := os.Open(paikka)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("Tiedostoa %s ei löydy. Tarkista, että projektin levy on kiinni.%w", filepath.Base(paikka), hiljaa{err})
	}
	if err != nil {
		return err
	}
	defer f.Close()
	i, err := f.Stat()
	if err != nil {
		return err
	}
	// Jos dataa ei liiku viiteen minuuttiin, yhteys on jumissa.
	vahti := time.AfterFunc(5*time.Minute, seis)
	defer vahti.Stop()
	var n atomic.Int64
	koodi, _, _, err := d.pyyda(c, "PUT", rel, laskuri{f, func(x int) { vahti.Reset(5 * time.Minute); ed(n.Add(int64(x))) }}, i.Size(), "Content-Type", "application/octet-stream")
	if err != nil {
		return fmt.Errorf("lähetys: %v", err)
	}
	if koodi != 200 && koodi != 201 && koodi != 204 {
		return davVirhe{koodi}
	}
	k, err := d.koko(c, rel)
	if err != nil {
		return err
	}
	if k != i.Size() {
		return fmt.Errorf("tiedosto %s jäi vajaaksi", path.Base(rel))
	}
	return nil
}
func (d *dav) kansio(c context.Context, rel string) error {
	k, _, _, err := d.pyyda(c, "MKCOL", rel, nil, 0)
	if err == nil && k != 201 && k != 405 && k != 200 {
		return davVirhe{k}
	}
	return err
}

// Kokeilee yhteyden ja oikeudet: tekee pienen testitiedoston ja poistaa sen.
func (d *dav) kokeile(c context.Context) error {
	k, _, s, err := d.pyyda(c, "PROPFIND", "", nil, 0, "Depth", "1")
	if err != nil {
		return errors.New("Hetzneriin ei saada yhteyttä. Tarkista osoite sekä alitilin asetukset WebDAV ja ulkoinen pääsy.")
	}
	if k != 207 {
		return davVirhe{k}
	}
	if regexp.MustCompile(`<[^>]*href>[^<]*/projektit/?<`).Match(s) {
		return errors.New("Alitilin kansio on väärä: se näkee kansion projektit ulkopuolelta. Vaihda Hetznerissä alitilin kansioksi projektit.")
	}
	b := make([]byte, 6)
	rand.Read(b)
	n := "cv-yhteystesti-" + hex.EncodeToString(b) + ".txt"
	k, _, _, err = d.pyyda(c, "PUT", n, strings.NewReader("testi"), 5)
	if err != nil {
		return errors.New("Yhteys katkesi kokeilun aikana. Yritä uudelleen.")
	}
	if k != 200 && k != 201 && k != 204 {
		return davVirhe{k}
	}
	k, _, _, err = d.pyyda(c, "DELETE", n, nil, 0)
	if err != nil || k >= 300 {
		return errors.New("Kirjoitus toimii, mutta testitiedostoa " + n + " ei voitu poistaa.")
	}
	return nil
}

func (o *ohjelma) yhdista(q pyynto) (any, error) {
	y := yhteystieto{strings.ToLower(strings.TrimSpace(q.Osoite)), strings.ToLower(strings.TrimSpace(q.Tunnus))}
	y.Osoite = strings.TrimSuffix(strings.TrimPrefix(y.Osoite, "https://"), "/")
	if y.Tunnus == "" {
		y.Tunnus, _, _ = strings.Cut(y.Osoite, ".")
	}
	if !osoiteMuoto.MatchString(y.Osoite) {
		return nil, errors.New("Osoitteen pitää olla alitilin osoite, esimerkiksi u123456-sub3.your-storagebox.de.")
	}
	if y.Tunnus != strings.TrimSuffix(y.Osoite, ".your-storagebox.de") {
		return nil, errors.New("Tunnus ja osoite eivät ole samasta alitilistä.")
	}
	sala := q.Salasana
	if sala == "" {
		sala, _ = avainnipusta(y.Tunnus)
	}
	if sala == "" {
		return nil, errors.New("Salasana puuttuu.")
	}
	c, x := context.WithTimeout(context.Background(), 40*time.Second)
	defer x()
	if err := uusiDav(y, sala).kokeile(c); err != nil {
		return nil, err
	}
	o.sala = sala
	huomio := ""
	if err := avainnippuun(y.Tunnus, sala); err != nil && os.Getenv("CV_SALASANA") == "" {
		huomio = "Yhteys toimii, mutta salasanaa ei saatu avainnippuun. Se kysytään uudelleen, kun avaat ohjelman seuraavan kerran."
	}
	if err := tallennaJson(hetznerPolku(), y); err != nil {
		return nil, err
	}
	return map[string]any{"tila": o.tila(), "huomio": huomio}, nil
}

type lahteva struct {
	rel, paikka, merkki string
	koko                int64
}

// Luettelo kansion 03_SIVUSTO tiedostoista ilman keskeneräisiä ja piilotettuja kuvauskertoja.
func lahtevat(juuri string, p *Projekti) (l []lahteva, tallella map[string]bool, err error) {
	siv := filepath.Join(juuri, "03_SIVUSTO")
	tallella = map[string]bool{}
	for _, d := range []string{"katselu", "aineisto"} {
		err = filepath.WalkDir(filepath.Join(siv, d), func(f string, e fs.DirEntry, er error) error {
			if er != nil {
				if errors.Is(er, fs.ErrNotExist) {
					return nil
				}
				return er
			}
			n := e.Name()
			if e.IsDir() || strings.HasPrefix(n, ".") || strings.HasSuffix(n, ".osa") || n == "Icon\r" {
				return nil
			}
			r, _ := filepath.Rel(siv, f)
			r = filepath.ToSlash(r)
			tallella[r] = true
			if r == "katselu/projekti.json" || r == JULKINENJSON {
				return nil
			}
			if pv := paivaPolussa.FindString(r); pv != "" {
				if k := p.Kerrat[pv]; k == nil || k.Sivulle == nil || k.Piilo {
					return nil
				}
			}
			i, er := e.Info()
			if er != nil {
				return er
			}
			l = append(l, lahteva{r, f, fmt.Sprint(i.Size(), " ", i.ModTime().Unix()), i.Size()})
			return nil
		})
		if err != nil {
			return
		}
	}
	// Kevyet tiedostot ensin
	slices.SortStableFunc(l, func(a, b lahteva) int { return int(min(max(a.koko-b.koko, -1), 1)) })
	return
}

func (o *ohjelma) lahetysTila(juuri string, p *Projekti) map[string]any {
	y, led := lueYhteys(), lueLahetetyt(juuri)
	l, _, _ := lahtevat(juuri, p)
	n, b := 0, int64(0)
	for _, x := range l {
		if led.Tunn != y.Tunnus || led.Tied[x.rel] != x.merkki {
			n, b = n+1, b+x.koko
		}
	}
	j, _ := os.Stat(filepath.Join(juuri, "03_SIVUSTO", "katselu", "projekti.json"))
	valmis := j != nil
	return map[string]any{"aika": led.Aika, "kpl": n, "koko": b, "valmis": valmis}
}

func (o *ohjelma) aloitaLahetys(q pyynto) (any, error) {
	j, p, err := o.projekti()
	if err != nil {
		return nil, err
	}
	y := lueYhteys()
	if y.Osoite == "" {
		return nil, errors.New("Yhdistä ensin Hetzneriin kohdassa Yhteys.")
	}
	for d, k := range p.Kerrat {
		if k.Kesken && k.Sivulle != nil && !k.Piilo {
			return nil, fmt.Errorf("Kuvauskerran %s versiot jäivät kesken. Tee ne ensin loppuun.", d)
		}
	}
	js := filepath.Join(j, "03_SIVUSTO", "katselu", "projekti.json")
	if _, err := os.Stat(js); err != nil {
		return nil, errors.New("Sivuston versioita ei ole vielä tehty.")
	}
	if o.sala == "" {
		if o.sala, _ = avainnipusta(y.Tunnus); o.sala == "" {
			return nil, errors.New("Hetznerin salasanaa ei löydy tältä koneelta. Anna se kohdassa Yhteys.")
		}
	}
	d := uusiDav(y, o.sala)
	o.kaynnista("laheta", q.Pvm, func(c context.Context) error { return o.lahetaKaikki(c, d, y, j, p) })
	return true, nil
}

func (o *ohjelma) lahetaKaikki(c context.Context, d *dav, y yhteystieto, juuri string, p *Projekti) error {
	l, tallella, err := lahtevat(juuri, p)
	if err != nil {
		return err
	}
	json := filepath.Join(juuri, "03_SIVUSTO", "katselu", "projekti.json")
	ala := p.Tunnus + "/"
	led := lueLahetetyt(juuri)
	odottaa := atomic.Int32{}
	odotus := func(b bool) {
		if b {
			odottaa.Add(1)
		} else {
			odottaa.Add(-1)
		}
	}
	// Jos kansio on tyhjennetty Hetznerissä tai tili on vaihtunut, kirjanpito ei enää pidä paikkaansa.
	var k int64
	if err = sitkeasti(c, odotus, func() (e error) { k, e = d.koko(c, ala+"katselu/projekti.json"); return }); err != nil {
		return err
	}
	if led.Tunn != y.Tunnus || (k < 0 && led.Aika != "") {
		led = lahetetyt{Tied: map[string]string{}}
	}
	led.Tunn = y.Tunnus
	var jono []lahteva
	var yht, perilla int64
	for _, x := range l {
		if led.Tied[x.rel] != x.merkki {
			jono = append(jono, x)
			yht += x.koko + 20000
		}
	}
	// Kansiot ensin, ylhäältä alas
	kans := map[string]bool{p.Tunnus: true, ala + "katselu": true}
	for _, x := range jono {
		for q := path.Dir(ala + x.rel); q != "."; q = path.Dir(q) {
			kans[q] = true
		}
	}
	var kl []string
	for q := range kans {
		kl = append(kl, q)
	}
	slices.Sort(kl)
	tila := func(t string, os float64) {
		o.tyo.l.Lock()
		o.tyo.Teksti, o.tyo.Osuus = t, os
		o.tyo.l.Unlock()
	}
	for i, q := range kl {
		tila(fmt.Sprintf("Kansiot %d / %d", i+1, len(kl)), 0)
		if err = sitkeasti(c, odotus, func() error { return d.kansio(c, q) }); err != nil {
			return err
		}
	}
	var lk sync.Mutex
	kesken := map[string]int64{}
	valmiit, talle := 0, time.Now()
	nayta := func() {
		s := perilla
		for _, n := range kesken {
			s += n
		}
		t := fmt.Sprintf("%d / %d tiedostoa, %d / %d Mt", valmiit, len(jono), s/1e6, yht/1e6)
		if odottaa.Load() > 0 {
			t += ". Yhteys katkesi, yritetään uudelleen"
		}
		tila(t, min(float64(s)/float64(max(yht, 1)), 1)*.99)
	}
	nayta()
	c2, seis := context.WithCancelCause(c)
	defer seis(nil)
	kanava := make(chan lahteva)
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for x := range kanava {
				err := sitkeasti(c2, func(b bool) { odotus(b); lk.Lock(); nayta(); lk.Unlock() }, func() error {
					return d.laheta(c2, x.paikka, ala+x.rel, func(n int64) { lk.Lock(); kesken[x.rel] = n; nayta(); lk.Unlock() })
				})
				if err != nil {
					seis(err)
					return
				}
				lk.Lock()
				delete(kesken, x.rel)
				perilla += x.koko + 20000
				valmiit++
				led.Tied[x.rel] = x.merkki
				if x.koko > 5e6 || time.Since(talle) > 5*time.Second {
					tallennaJson(lahetysPolku(juuri), led)
					talle = time.Now()
				}
				nayta()
				lk.Unlock()
			}
		}()
	}
syota:
	for _, x := range jono {
		select {
		case kanava <- x:
		case <-c2.Done():
			break syota
		}
	}
	close(kanava)
	wg.Wait()
	if err = tallennaJson(lahetysPolku(juuri), led); err != nil {
		return err
	}
	if c.Err() != nil {
		return c.Err()
	}
	if c2.Err() != nil {
		return context.Cause(c2)
	}
	tila("Avataan sivulle", .99)
	if err = sitkeasti(c, odotus, func() error { return d.laheta(c, json, ala+"katselu/projekti.json", func(int64) {}) }); err != nil {
		return err
	}
	// Julkinen osa viimeisenä. Jos sitä ei enää ole, se poistetaan alempana.
	if tallella[JULKINENJSON] {
		if err = sitkeasti(c, odotus, func() error {
			return d.laheta(c, filepath.Join(juuri, "03_SIVUSTO", filepath.FromSlash(JULKINENJSON)), ala+JULKINENJSON, func(int64) {})
		}); err != nil {
			return err
		}
		led.Tied[JULKINENJSON] = "lähetetty"
	}
	// Omat aiemmin lähetetyt tiedostot, joita ei enää ole kansiossa 03_SIVUSTO, esimerkiksi vaihdettu kuva. Muihin ei kosketa.
	var pois []string
	for r := range led.Tied {
		if !tallella[r] {
			pois = append(pois, r)
		}
	}
	for i, r := range pois {
		tila(fmt.Sprintf("Poistetaan vanhoja versioita %d / %d", i+1, len(pois)), .99)
		if err = sitkeasti(c, odotus, func() error {
			k, _, _, e := d.pyyda(c, "DELETE", ala+r, nil, 0)
			if e == nil && k >= 300 && k != 404 {
				return davVirhe{k}
			}
			return e
		}); err != nil {
			return err
		}
		delete(led.Tied, r)
	}
	led.Aika = time.Now().Format("2006-01-02 15:04")
	return tallennaJson(lahetysPolku(juuri), led)
}
