package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Pieni matkittu Storage Box, joka katkoo yhteyksiä.
type matkittu struct {
	l     sync.Mutex
	tied  map[string]string
	kans  map[string]bool
	jarj  []string
	n     int
	katko int // joka n:s lähetys epäonnistuu
	koodi int
}

func (m *matkittu) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	m.l.Lock()
	defer m.l.Unlock()
	if u, s, _ := r.BasicAuth(); u != "u1-sub3" || s != "oikea" {
		w.WriteHeader(401)
		return
	}
	p := strings.Trim(r.URL.Path, "/")
	switch r.Method {
	case "MKCOL":
		if m.kans[p] {
			w.WriteHeader(405)
		} else if d := path.Dir(p); d != "." && !m.kans[d] {
			w.WriteHeader(409)
		} else {
			m.kans[p] = true
			w.WriteHeader(201)
		}
	case "PUT":
		if m.koodi > 0 {
			w.WriteHeader(m.koodi)
			return
		}
		if m.n++; m.katko > 0 && m.n%m.katko == 0 {
			m.tied[p] = string(b[:len(b)/2])
			panic(http.ErrAbortHandler)
		}
		if !m.kans[path.Dir(p)] {
			w.WriteHeader(409)
			return
		}
		m.tied[p] = string(b)
		m.jarj = append(m.jarj, p)
		w.WriteHeader(201)
	case "HEAD":
		if s, on := m.tied[p]; on {
			w.Header().Set("Content-Length", itoa(len(s)))
		} else {
			w.WriteHeader(404)
		}
	case "DELETE":
		delete(m.tied, p)
		w.WriteHeader(204)
	}
}
func itoa(n int) string {
	s := ""
	for ok := true; ok; ok = n > 0 {
		s, n = string(rune('0'+n%10))+s, n/10
	}
	return s
}

func TestLahetys(t *testing.T) {
	for i := range TAUOT {
		TAUOT[i] = time.Millisecond
	}
	m := &matkittu{tied: map[string]string{}, kans: map[string]bool{}, katko: 3}
	s := httptest.NewServer(m)
	defer s.Close()
	t.Setenv("CV_HETZNER", s.URL)
	j := t.TempDir()
	kirj := func(r, x string) {
		p := filepath.Join(j, "03_SIVUSTO", filepath.FromSlash(r))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(x), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a := "aineisto/2026-12-29 Viikko 53/Ilmakuvat/raisionlahti_2026-12-29_ilmakuva_01.jpg"
	kirj("katselu/projekti.json", "{}")
	kirj("katselu/kuvat/2026-12-29_ilma_01_600.jpg", "pieni")
	kirj("katselu/tiilet/2026-12-29/0/d/0/0.jpg", "tiili")
	kirj("katselu/tiilet/2026-12-29/esi.jpg", "")
	kirj("katselu/kuvat/2027-01-12_ilma_01_600.jpg", "kesken")
	kirj("katselu/kuvat/.DS_Store", "x")
	kirj("katselu/kuvat/2026-12-29_ilma_02_600.jpg.osa", "x")
	kirj(a, strings.Repeat("iso", 50000))
	p := &Projekti{Tunnus: "raisionlahti", Kerrat: map[string]*Kerta{"2026-12-29": {Sivulle: map[string]any{}}, "2027-01-12": {}}}
	y := yhteystieto{"u1-sub3.your-storagebox.de", "u1-sub3"}
	o := &ohjelma{}
	laheta := func(sala string) error { return o.lahetaKaikki(context.Background(), uusiDav(y, sala), y, j, p) }
	if err := laheta("vaara"); err == nil || len(m.tied) > 0 {
		t.Fatal("väärä salasana kelpasi", err)
	}
	// Vieras tiedosto ei saa kadota
	m.kans["raisionlahti"], m.kans["raisionlahti/katselu"] = true, true
	m.tied["raisionlahti/katselu/vieras.svg"] = "oma"
	if err := laheta("oikea"); err != nil {
		t.Fatal(err)
	}
	if len(m.tied) != 6 || len(m.tied["raisionlahti/"+a]) != 150000 {
		t.Fatal("väärät tiedostot", len(m.tied))
	}
	if m.jarj[len(m.jarj)-1] != "raisionlahti/katselu/projekti.json" {
		t.Fatal("projekti.json ei lähtenyt viimeisenä")
	}
	// Toinen lähetys: vain projekti.json, ja poistettu tiedosto häviää
	m.katko, m.jarj = 0, nil
	os.Remove(filepath.Join(j, "03_SIVUSTO", "katselu", "kuvat", "2026-12-29_ilma_01_600.jpg"))
	if err := laheta("oikea"); err != nil || len(m.jarj) != 1 {
		t.Fatal(err, m.jarj)
	}
	if _, on := m.tied["raisionlahti/katselu/kuvat/2026-12-29_ilma_01_600.jpg"]; on || m.tied["raisionlahti/katselu/vieras.svg"] != "oma" {
		t.Fatal("poisto meni väärin")
	}
	// Tyhjennetty Hetzner: kaikki uudelleen
	m.tied = map[string]string{}
	if err := laheta("oikea"); err != nil || len(m.tied) != 4 {
		t.Fatal(err, len(m.tied))
	}
	// Ei oikeutta: pysähtyy heti, projekti.json ei vaihdu
	m.koodi = 403
	kirj("katselu/kuvat/2026-12-29_ilma_03_600.jpg", "uusi")
	kirj("katselu/projekti.json", "{uusi}")
	if err := laheta("oikea"); err == nil || !strings.Contains(err.Error(), "kirjoitusoikeutta") || m.tied["raisionlahti/katselu/projekti.json"] != "{}" {
		t.Fatal(err)
	}
}
