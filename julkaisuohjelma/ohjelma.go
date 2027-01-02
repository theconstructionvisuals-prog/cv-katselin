package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

type kansio struct{ Id, Nimi, Laji string }

const HERO = "10_HEROVIDEO"

var KANSIOT = []kansio{
	{"01_360_KUVAT", "Sisätilojen 360-kuvat", "kuva"},
	{"02_360_VIDEOT", "360-video", "video"},
	{"03_DRONE360", "Dronen 360-kuva", "kuva"},
	{"04_DRONEKUVAT", "Ilmakuvat dronella", "kuva"},
	{"05_DRONEVIDEOT", "Dronevideot", "video"},
	{"06_VALOKUVAT", "Valokuvat", "kuva"},
	{"07_3D_MALLIT", "3D-mallit", "malli"},
	{"08_FPV_VIDEOT", "FPV-video", "video"},
	{"09_360_PIHA", "Pihan 360-kuvat", "kuva"},
	{HERO, "Etusivun herovideo", "video"},
}
var PAATTEET = map[string][]string{
	"kuva":  {".jpg", ".jpeg", ".png", ".tif", ".tiff", ".heic"},
	"video": {".mp4", ".mov"},
	"malli": {".glb", ".obj", ".zip"},
}
var pvmMuoto = regexp.MustCompile(`^20\d\d-\d\d-\d\d$`)
var tunnusMuoto = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$`)
var ytMuoto = regexp.MustCompile(`^https://(?:www\.|m\.)?(?:youtube\.com/(?:watch\?(?:[^#]*&)?v=|shorts/|live/|embed/)|youtu\.be/)([\w-]{11})(?:$|[?&/#])`)

type Tiedot struct {
	Vaihe     string  `json:"vaihe"`
	Valmius   int     `json:"valmius"`
	Saa       string  `json:"saa"`
	Kierros   string  `json:"kierros"`
	Kansi     string  `json:"kansi"` // kansio/tiedosto
	Video     string  `json:"video"` // sivulla näkyvä dronevideo
	Fpv       string  `json:"fpv"`
	Avaus     string  `json:"avaus"` // nykyinen, uusi, ei
	AvausVid  string  `json:"avausVideo"`
	AvausAlku float64 `json:"avausAlku"`
	Alku360   float64 `json:"alku360"`
	Sumennus  bool    `json:"sumennus"`
}
type Kerta struct {
	Tiedot
	Piilo   bool              `json:"piilo"`
	Julki   bool              `json:"julkinen"` // kuvauskerta saa näkyä sivun julkisessa osassa
	Kesken  bool              `json:"kesken"`   // versioiden teko alkoi mutta ei valmistunut
	Valmis  string            `json:"valmis"`   // milloin sivuston versiot tehtiin
	Sivulle map[string]any    `json:"sivulle"`  // projekti.json: kerrat[]
	Lataus  []map[string]any  `json:"lataus"`
	Avausv  string            `json:"avausv"`
	Tehdyt  map[string]string `json:"tehdyt"` // tuotos -> lähteen tunniste, jottei samaa tehdä kahdesti
}
type Projekti struct {
	Tunnus  string            `json:"tunnus"`
	Nimi    string            `json:"nimi"`
	Kuvaus  string            `json:"kuvaus"`
	Tilaaja string            `json:"tilaaja"`
	Alkoi   string            `json:"alkoi"`
	Vali    string            `json:"vali"`
	Sisalto string            `json:"sisalto"`
	Julki   map[string]bool   `json:"julkiset"` // osiot, jotka saavat näkyä ilman salasanaa: ilmakuvat, video, drone360
	Kerrat  map[string]*Kerta `json:"kerrat"`
}
type asetus struct {
	Projektit []string `json:"projektit"`
	Nyt       string   `json:"nyt"`
}
type ohjelma struct {
	l    sync.Mutex
	a    asetus
	pk   map[string][]byte // pikkukuvat muistissa
	pkl  sync.Mutex
	port chan bool
	tyo  tyo
	sala string // Hetznerin salasana, vain muistissa ja avainnipussa
}

func luoOhjelma() *ohjelma {
	o := &ohjelma{pk: map[string][]byte{}, port: make(chan bool, 2)}
	if b, err := os.ReadFile(filepath.Join(tukikansio(), "asetukset.json")); err == nil {
		json.Unmarshal(b, &o.a)
	}
	for _, j := range o.a.Projektit {
		taydenna(j)
	}
	return o
}
func tallennaJson(p string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err = os.WriteFile(p+".osa", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".osa", p)
}
func (o *ohjelma) tallennaAsetus() error {
	return tallennaJson(filepath.Join(tukikansio(), "asetukset.json"), o.a)
}
func tiedostoPolku(juuri string) string { return filepath.Join(juuri, "00_PROJEKTI", "julkaisu.json") }
func lueProjekti(juuri string) (*Projekti, error) {
	b, err := os.ReadFile(tiedostoPolku(juuri))
	if err != nil {
		return nil, err
	}
	p := &Projekti{}
	if err = json.Unmarshal(b, p); err != nil {
		return nil, fmt.Errorf("projektin tiedot ovat rikki: %w", err)
	}
	if p.Kerrat == nil {
		p.Kerrat = map[string]*Kerta{}
	}
	return p, nil
}
func (o *ohjelma) projekti() (string, *Projekti, error) {
	if o.a.Nyt == "" {
		return "", nil, errors.New("Valitse ensin projekti.")
	}
	p, err := lueProjekti(o.a.Nyt)
	if err != nil {
		return "", nil, fmt.Errorf("Projektin kansiota ei löydy tai sitä ei voi lukea: %s", o.a.Nyt)
	}
	return o.a.Nyt, p, nil
}
func kertakansio(juuri, pvm string) string {
	return filepath.Join(juuri, "02_JULKAISTAVAT", strings.ReplaceAll(pvm, "-", "_"))
}

// Lisää aiempien kuvauspäivien kansioihin ne alikansiot, jotka puuttuvat.
func taydenna(juuri string) {
	d, _ := os.ReadDir(filepath.Join(juuri, "02_JULKAISTAVAT"))
	for _, x := range d {
		if x.IsDir() && pvmMuoto.MatchString(strings.ReplaceAll(x.Name(), "_", "-")) {
			for _, k := range KANSIOT {
				os.Mkdir(filepath.Join(juuri, "02_JULKAISTAVAT", x.Name(), k.Id), 0o755)
			}
		}
	}
}

// Palauttaa vuoden ja viikon.
func viikko(pvm string) (int, int) {
	t, _ := time.Parse("2006-01-02", pvm)
	return t.ISOWeek()
}

// ---- Kansion sisältö
type tiedosto struct {
	Nimi  string `json:"nimi"`
	Koko  int64  `json:"koko"`
	Aika  int64  `json:"aika"`
	Kelpo bool   `json:"kelpo"`
	W     int    `json:"w,omitempty"`
	H     int    `json:"h,omitempty"`
}
type kansioTila struct {
	Id     string     `json:"id"`
	Nimi   string     `json:"nimi"`
	Laji   string     `json:"laji"`
	On     bool       `json:"on"`
	Tied   []tiedosto `json:"tiedostot"`
	Virhe  []string   `json:"virheet"`
	Huomio []string   `json:"huomiot"`
}

func lueKansio(p string, k kansio) kansioTila {
	t := kansioTila{Id: k.Id, Nimi: k.Nimi, Laji: k.Laji, Tied: []tiedosto{}, Virhe: []string{}, Huomio: []string{}}
	l, err := os.ReadDir(filepath.Join(p, k.Id))
	if err != nil {
		return t
	}
	t.On = true
	for _, f := range l {
		n := f.Name()
		if strings.HasPrefix(n, ".") || n == "Icon\r" {
			continue
		}
		if f.IsDir() {
			t.Huomio = append(t.Huomio, "Alikansiota "+n+" ei lueta. Siirrä tiedostot suoraan tähän kansioon.")
			continue
		}
		i, err := f.Info()
		if err != nil {
			continue
		}
		x := tiedosto{Nimi: n, Koko: i.Size(), Aika: i.ModTime().UnixMilli(), Kelpo: slices.Contains(PAATTEET[k.Laji], strings.ToLower(filepath.Ext(n))) && i.Size() > 0}
		if !x.Kelpo {
			t.Huomio = append(t.Huomio, n+" jää pois: "+map[bool]string{true: "tiedosto on tyhjä.", false: "tiedostomuotoa ei julkaista."}[i.Size() == 0])
		}
		t.Tied = append(t.Tied, x)
	}
	sort.Slice(t.Tied, func(a, b int) bool { return strings.ToLower(t.Tied[a].Nimi) < strings.ToLower(t.Tied[b].Nimi) })
	return t
}
func (t *kansioTila) kelvot() (r []tiedosto) {
	for _, x := range t.Tied {
		if x.Kelpo {
			r = append(r, x)
		}
	}
	return
}
func tarkista(p string) []kansioTila {
	var u []kansioTila
	for _, k := range KANSIOT {
		t := lueKansio(p, k)
		if k.Laji == "kuva" {
			for i := range t.Tied {
				x := &t.Tied[i]
				if !x.Kelpo {
					continue
				}
				var err error
				if x.W, x.H, err = mitat(filepath.Join(p, k.Id, x.Nimi)); err != nil {
					t.Virhe = append(t.Virhe, "Kuvaa "+x.Nimi+" ei voi avata. Jos kopiointi on kesken, odota ja tarkista uudelleen.")
				} else if strings.Contains(k.Id, "360") && x.W != 2*x.H {
					t.Virhe = append(t.Virhe, fmt.Sprintf("%s on %d × %d. Leveyden pitää olla tasan kaksi kertaa korkeus. Vie kuva uudelleen ilman rajausta.", x.Nimi, x.W, x.H))
				}
			}
		}
		n := len(t.kelvot())
		switch k.Id {
		case "03_DRONE360":
			if n > 1 {
				t.Virhe = append(t.Virhe, "Kansiossa on monta kuvaa. Jätä tähän vain yksi, vakiopaikasta otettu.")
			}
		case HERO:
			if n > 1 {
				t.Virhe = append(t.Virhe, "Kansiossa on monta videota. Jätä tähän vain yksi.")
			} else if n == 1 {
				if d, err := kesto(filepath.Join(p, k.Id, t.kelvot()[0].Nimi)); err != nil {
					t.Virhe = append(t.Virhe, err.Error())
				} else if d > 20 {
					t.Huomio = append(t.Huomio, fmt.Sprintf("Video kestää %.0f sekuntia. Suositus on 8–15 sekuntia, jotta etusivu aukeaa nopeasti.", d))
				}
			}
		case "01_360_KUVAT", "09_360_PIHA":
			if n > 0 {
				t.Huomio = append(t.Huomio, "Kuvat tulevat nyt vain asiakkaan ladattaviksi. Pohjakuvan pisteet lisätään ohjelmaan myöhemmin.")
			}
		case "06_VALOKUVAT":
			if n > 0 {
				t.Huomio = append(t.Huomio, "Kuvat näkyvät sivun Tiedostot-osiossa. Omaa kuvagalleriaa valokuville ei vielä ole.")
			}
		}
		u = append(u, t)
	}
	return u
}

// ---- Käyttöliittymän kutsut
type pyynto struct {
	Tapa, Pvm, Polku, Kansio, Nimi string
	Osoite, Tunnus, Salasana       string
	Piilo, Julkinen                bool
	Tiedot                         Tiedot
	Projekti                       Projekti
}

func vastaa(w http.ResponseWriter, v any, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		w.WriteHeader(400)
		v = map[string]string{"virhe": err.Error()}
	}
	json.NewEncoder(w).Encode(v)
}
func (o *ohjelma) reitit() http.Handler {
	m := http.NewServeMux()
	ui, _ := fs.Sub(web, "web")
	m.Handle("GET /", http.FileServerFS(ui))
	post := func(p string, f func(q pyynto) (any, error)) {
		m.HandleFunc("POST "+p, func(w http.ResponseWriter, r *http.Request) {
			var q pyynto
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q); err != nil {
				vastaa(w, nil, err)
				return
			}
			if q.Pvm != "" {
				if _, err := time.Parse("2006-01-02", q.Pvm); err != nil || !pvmMuoto.MatchString(q.Pvm) {
					vastaa(w, nil, errors.New("Päivämäärä ei kelpaa."))
					return
				}
			}
			v, err := f(q)
			vastaa(w, v, err)
		})
	}
	lukittu := func(f func(q pyynto) (any, error)) func(q pyynto) (any, error) {
		return func(q pyynto) (any, error) {
			o.l.Lock()
			defer o.l.Unlock()
			if o.tyo.kaynnissa() {
				return nil, errors.New("Odota, että käynnissä oleva työ valmistuu.")
			}
			return f(q)
		}
	}
	m.HandleFunc("GET /api/tila", func(w http.ResponseWriter, r *http.Request) { o.l.Lock(); defer o.l.Unlock(); vastaa(w, o.tila(), nil) })
	m.HandleFunc("GET /api/yhteys", o.yhteys)
	m.HandleFunc("GET /api/pikku", o.pikkukuva)
	m.HandleFunc("GET /api/video", func(w http.ResponseWriter, r *http.Request) {
		p, err := o.lahde(r.URL.Query().Get("pvm"), r.URL.Query().Get("k"), r.URL.Query().Get("n"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p)
	})
	m.HandleFunc("GET /esikatselu/", o.esikatselu)
	post("/api/valitse", func(q pyynto) (any, error) {
		p, err := valitseKansio(q.Tapa)
		return map[string]string{"polku": p}, err
	})
	post("/api/uusi", lukittu(o.uusi))
	post("/api/avaa", lukittu(o.avaaProjekti))
	post("/api/projekti", lukittu(o.muutaProjekti))
	post("/api/kansiot", lukittu(o.luoKansiot))
	post("/api/tiedot", lukittu(o.tallennaTiedot))
	post("/api/piilo", lukittu(o.piilota))
	post("/api/julkinen", lukittu(o.julkista))
	post("/api/tee", lukittu(o.aloita))
	post("/api/laheta", lukittu(o.aloitaLahetys))
	post("/api/yhdista", lukittu(o.yhdista))
	post("/api/tarkista", func(q pyynto) (any, error) {
		o.l.Lock()
		j, _, err := o.projekti()
		o.l.Unlock()
		if err != nil || q.Pvm == "" {
			return nil, err
		}
		taydenna(j)
		return tarkista(kertakansio(j, q.Pvm)), nil
	})
	post("/api/keskeyta", func(q pyynto) (any, error) { o.tyo.lopeta(); return true, nil })
	post("/api/finder", func(q pyynto) (any, error) {
		o.l.Lock()
		j, _, err := o.projekti()
		o.l.Unlock()
		if err != nil {
			return nil, err
		}
		k := j
		if q.Kansio == "sivusto" {
			k = filepath.Join(j, "03_SIVUSTO")
		} else if q.Pvm != "" {
			k = kertakansio(j, q.Pvm)
		}
		avaa(k)
		return true, nil
	})
	return m
}

// Avoin yhteys kertoo, että ikkuna on auki. Samaa reittiä kulkee työn eteneminen.
func (o *ohjelma) yhteys(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	auki.Add(1)
	defer auki.Add(-1)
	ed := ""
	for i := 0; ; i++ {
		b, _ := json.Marshal(o.tyo.tilanne())
		if s := string(b); s != ed || i%40 == 0 {
			ed = s
			if _, err := fmt.Fprintf(w, "data: %s\n\n", s); err != nil {
				return
			}
			w.(http.Flusher).Flush()
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(250 * time.Millisecond):
		}
	}
}
func (o *ohjelma) tila() any {
	type lyh struct {
		Polku string `json:"polku"`
		Nimi  string `json:"nimi"`
		Loyty bool   `json:"loytyy"`
	}
	l := []lyh{}
	for _, p := range o.a.Projektit {
		x := lyh{Polku: p, Nimi: filepath.Base(p)}
		if q, err := lueProjekti(p); err == nil {
			x.Nimi, x.Loyty = q.Nimi, true
		}
		l = append(l, x)
	}
	r := map[string]any{"projektit": l, "nyt": o.a.Nyt, "versio": VERSIO, "projekti": nil, "tyo": o.tyo.tilanne(), "hetzner": lueYhteys()}
	if j, p, err := o.projekti(); err == nil {
		r["projekti"], r["lahetys"] = p, o.lahetysTila(j, p)
		var pv []string
		d, _ := os.ReadDir(filepath.Join(j, "02_JULKAISTAVAT"))
		for _, x := range d {
			if s := strings.ReplaceAll(x.Name(), "_", "-"); x.IsDir() && pvmMuoto.MatchString(s) {
				pv = append(pv, s)
			}
		}
		slices.Sort(pv)
		slices.Reverse(pv)
		r["kansiot"] = pv
	}
	return r
}
func valitseKansio(tapa string) (string, error) {
	if k := os.Getenv("CV_VALITSE"); k != "" {
		return k, nil
	}
	if runtime.GOOS != "darwin" {
		return "", errors.New("Kansion valinta toimii vain Macissa.")
	}
	t := "Valitse kansio, jonka sisään uusi projektikansio tehdään"
	if tapa == "avaa" {
		t = "Valitse projektin kansio"
	}
	b, err := exec.Command("/usr/bin/osascript", "-e", "activate", "-e", `POSIX path of (choose folder with prompt "`+t+`")`).CombinedOutput()
	s := strings.TrimSpace(string(b))
	if err != nil {
		if strings.Contains(s, "-128") {
			return "", nil
		}
		return "", errors.New("Kansion valinta ei auennut: " + s)
	}
	return filepath.Clean(s), nil
}
func siistiNimi(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 100 || strings.ContainsAny(s, "/:\\") || strings.HasPrefix(s, ".") {
		return "", errors.New("Projektin nimi puuttuu tai siinä on merkki, joka ei käy kansion nimeen.")
	}
	return s, nil
}
func (o *ohjelma) uusi(q pyynto) (any, error) {
	n, err := siistiNimi(q.Projekti.Nimi)
	if err != nil {
		return nil, err
	}
	if i, err := os.Stat(q.Polku); q.Polku == "" || err != nil || !i.IsDir() {
		return nil, errors.New("Valitse ensin paikka projektikansiolle.")
	}
	return o.alusta(filepath.Join(q.Polku, n), q.Projekti)
}
func (o *ohjelma) avaaProjekti(q pyynto) (any, error) {
	i, err := os.Stat(q.Polku)
	if q.Polku == "" || err != nil || !i.IsDir() {
		return nil, errors.New("Kansiota ei löydy.")
	}
	if _, err := os.Stat(tiedostoPolku(q.Polku)); err == nil {
		if _, err := lueProjekti(q.Polku); err != nil {
			return nil, err
		}
		return o.valitse(q.Polku)
	}
	if q.Projekti.Tunnus == "" {
		return map[string]any{"puuttuu": true, "nimi": filepath.Base(q.Polku)}, nil
	}
	return o.alusta(q.Polku, q.Projekti)
}

// Tekee vain puuttuvat kansiot. Olemassa oleviin ei kosketa.
func (o *ohjelma) alusta(juuri string, p Projekti) (any, error) {
	if !tunnusMuoto.MatchString(p.Tunnus) {
		return nil, errors.New("Tunnuksessa voi olla vain pieniä kirjaimia a–z, numeroita ja tavuviivoja, vähintään 3 merkkiä.")
	}
	if _, err := os.Stat(tiedostoPolku(juuri)); err == nil {
		return nil, errors.New("Tällä nimellä on jo projekti. Avaa se kohdasta Avaa kansio.")
	}
	for _, k := range []string{"00_PROJEKTI", "01_ALKUPERAISET", "02_JULKAISTAVAT"} {
		if err := os.MkdirAll(filepath.Join(juuri, k), 0o755); err != nil {
			return nil, fmt.Errorf("Kansiota ei voitu tehdä: %w", err)
		}
	}
	p.Nimi = strings.TrimSpace(p.Nimi)
	p.Kerrat = map[string]*Kerta{}
	if p.Kuvaus == "" {
		p.Kuvaus = "Projektissa dokumentoidaan rakennusprojektin etenemistä säännöllisen, sovitun aikataulun mukaan visuaalisin keinoin."
	}
	if err := tallennaJson(tiedostoPolku(juuri), p); err != nil {
		return nil, err
	}
	return o.valitse(juuri)
}
func (o *ohjelma) valitse(juuri string) (any, error) {
	if !slices.Contains(o.a.Projektit, juuri) {
		o.a.Projektit = append(o.a.Projektit, juuri)
	}
	o.a.Nyt = juuri
	return o.tila(), o.tallennaAsetus()
}
func (o *ohjelma) muutaProjekti(q pyynto) (any, error) {
	j, p, err := o.projekti()
	if err != nil {
		return nil, err
	}
	if p.Nimi = strings.TrimSpace(q.Projekti.Nimi); p.Nimi == "" {
		return nil, errors.New("Projektin nimi puuttuu.")
	}
	p.Kuvaus, p.Tilaaja, p.Alkoi, p.Vali, p.Sisalto = q.Projekti.Kuvaus, q.Projekti.Tilaaja, q.Projekti.Alkoi, q.Projekti.Vali, q.Projekti.Sisalto
	p.Julki = map[string]bool{}
	for _, x := range JULKISET {
		if q.Projekti.Julki[x] {
			p.Julki[x] = true
		}
	}
	if err = tallennaJson(tiedostoPolku(j), p); err == nil {
		err = kirjoitaSivusto(j, p)
	}
	return o.tila(), err
}
func (o *ohjelma) luoKansiot(q pyynto) (any, error) {
	j, _, err := o.projekti()
	if err != nil {
		return nil, err
	}
	if q.Pvm == "" {
		return nil, errors.New("Valitse kuvauspäivä.")
	}
	l := []string{filepath.Join(j, "01_ALKUPERAISET", strings.ReplaceAll(q.Pvm, "-", "_"))}
	for _, k := range KANSIOT {
		l = append(l, filepath.Join(kertakansio(j, q.Pvm), k.Id))
	}
	for _, k := range l {
		if err := os.MkdirAll(k, 0o755); err != nil {
			return nil, fmt.Errorf("Kansiota ei voitu tehdä: %w", err)
		}
	}
	return o.tila(), nil
}
func (o *ohjelma) tallennaTiedot(q pyynto) (any, error) {
	j, p, err := o.projekti()
	if err != nil {
		return nil, err
	}
	if q.Pvm == "" {
		return nil, errors.New("Valitse kuvauspäivä.")
	}
	k := p.Kerrat[q.Pvm]
	if k == nil {
		k = &Kerta{}
		p.Kerrat[q.Pvm] = k
	}
	q.Tiedot.Valmius = min(max(q.Tiedot.Valmius, 0), 100)
	k.Tiedot = q.Tiedot
	return true, tallennaJson(tiedostoPolku(j), p)
}
func (o *ohjelma) piilota(q pyynto) (any, error) {
	j, p, err := o.projekti()
	if err != nil {
		return nil, err
	}
	k := p.Kerrat[q.Pvm]
	if k == nil {
		return nil, errors.New("Kuvauskertaa ei löydy.")
	}
	k.Piilo = q.Piilo
	if err = tallennaJson(tiedostoPolku(j), p); err == nil {
		err = kirjoitaSivusto(j, p)
	}
	return o.tila(), err
}

// Lähdetiedosto haetaan aina kansion oikeasta sisällöstä, ei pyynnön polusta.
func (o *ohjelma) lahde(pvm, k, n string) (string, error) {
	o.l.Lock()
	j, _, err := o.projekti()
	o.l.Unlock()
	if err != nil {
		return "", err
	}
	if !pvmMuoto.MatchString(pvm) {
		return "", errors.New("pvm")
	}
	for _, x := range KANSIOT {
		if x.Id == k {
			t := lueKansio(kertakansio(j, pvm), x)
			for _, f := range t.kelvot() {
				if f.Nimi == n {
					return filepath.Join(kertakansio(j, pvm), k, n), nil
				}
			}
		}
	}
	return "", errors.New("tiedostoa ei löydy")
}
func (o *ohjelma) pikkukuva(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p, err := o.lahde(q.Get("pvm"), q.Get("k"), q.Get("n"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	i, err := os.Stat(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	a := fmt.Sprint(p, i.Size(), i.ModTime().UnixNano())
	o.pkl.Lock()
	b := o.pk[a]
	o.pkl.Unlock()
	if b == nil {
		o.port <- true
		b, err = func() ([]byte, error) {
			defer func() { <-o.port }()
			var m *image.RGBA
			if m, err = avaaKuva(p); err != nil {
				return nil, err
			}
			t, err := os.CreateTemp("", "cv-*.jpg")
			if err != nil {
				return nil, err
			}
			t.Close()
			defer os.Remove(t.Name())
			if err = tallennaJpg(pienenna(m, 720), t.Name(), 80); err != nil {
				return nil, err
			}
			return os.ReadFile(t.Name())
		}()
		if err != nil {
			http.Error(w, err.Error(), 415)
			return
		}
		o.pkl.Lock()
		o.pk[a] = b
		o.pkl.Unlock()
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Write(b)
}

// Esikatselu on oikea projektisivu, joka lukee tämän koneen valmiita versioita.
func (o *ohjelma) esikatselu(w http.ResponseWriter, r *http.Request) {
	s := strings.TrimPrefix(r.URL.Path, "/esikatselu/")
	if a, ok := strings.CutPrefix(s, "a/"); ok {
		o.l.Lock()
		j, _, err := o.projekti()
		o.l.Unlock()
		if err != nil || !fs.ValidPath(a) {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, os.DirFS(filepath.Join(j, "03_SIVUSTO")), a)
		return
	}
	if s == "" {
		b, _ := web.ReadFile("web/sivu/sivu.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		j := ""
		if r.URL.Query().Has("julkinen") {
			j = ";window.PROJEKTI_JULKINEN=true"
		}
		w.Write([]byte(strings.Replace(string(b), "<title>Projektisivun malli</title>", "<title>Esikatselu</title><script>window.PROJEKTI_JUURI='/esikatselu/a/katselu/'"+j+"</script>", 1)))
		return
	}
	http.ServeFileFS(w, r, web, "web/sivu/"+s)
}
