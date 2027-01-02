package main

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type tyo struct {
	l      sync.Mutex
	kay    bool
	Laji   string  // tee, laheta
	Pvm    string  `json:"pvm"`
	Teksti string  `json:"teksti"`
	Osuus  float64 `json:"osuus"`
	Virhe  string  `json:"virhe"`
	Loppui string  `json:"loppui"` // valmis, virhe, keskeytetty
	x      context.CancelFunc
}

func (t *tyo) kaynnissa() bool { t.l.Lock(); defer t.l.Unlock(); return t.kay }
func (t *tyo) lopeta() {
	t.l.Lock()
	defer t.l.Unlock()
	if t.x != nil {
		t.x()
	}
}
func (t *tyo) tilanne() map[string]any {
	t.l.Lock()
	defer t.l.Unlock()
	return map[string]any{"kay": t.kay, "laji": t.Laji, "pvm": t.Pvm, "teksti": t.Teksti, "osuus": t.Osuus, "virhe": t.Virhe, "loppui": t.Loppui}
}

func ffmpeg() string {
	if p := os.Getenv("CV_FFMPEG"); p != "" {
		return p
	}
	o, _ := os.Executable()
	if o, err := filepath.EvalSymlinks(o); err == nil {
		return filepath.Join(filepath.Dir(o), "ffmpeg")
	}
	return "ffmpeg"
}

var kestoMuoto = regexp.MustCompile(`Duration: (\d+):(\d+):([\d.]+)`)

func kesto(p string) (float64, error) {
	b, _ := exec.Command(ffmpeg(), "-hide_banner", "-i", p).CombinedOutput()
	m := kestoMuoto.FindSubmatch(b)
	if m == nil || !strings.Contains(string(b), "Video:") {
		return 0, fmt.Errorf("Videota %s ei voitu avata.", filepath.Base(p))
	}
	h, _ := strconv.ParseFloat(string(m[1]), 64)
	i, _ := strconv.ParseFloat(string(m[2]), 64)
	s, _ := strconv.ParseFloat(string(m[3]), 64)
	return h*3600 + i*60 + s, nil
}
func aja(c context.Context, pituus float64, ed func(float64), ulos string, a ...string) error {
	os.MkdirAll(filepath.Dir(ulos), 0o755)
	osa := ulos + ".osa"
	a = append([]string{"-hide_banner", "-nostdin", "-y", "-loglevel", "error", "-progress", "pipe:1"}, append(a, osa)...)
	k := exec.CommandContext(c, ffmpeg(), a...)
	var v strings.Builder
	k.Stderr = &v
	p, err := k.StdoutPipe()
	if err != nil {
		return err
	}
	if err = k.Start(); err != nil {
		return fmt.Errorf("Videotyökalu ei käynnisty: %w", err)
	}
	b := make([]byte, 4096)
	for {
		n, e := p.Read(b)
		for _, r := range strings.Split(string(b[:n]), "\n") {
			if s, ok := strings.CutPrefix(r, "out_time_ms="); ok {
				if u, e := strconv.ParseFloat(strings.TrimSpace(s), 64); e == nil && pituus > 0 {
					ed(min(u/1e6/pituus, 1))
				}
			}
		}
		if e != nil {
			break
		}
	}
	if err = k.Wait(); err != nil {
		os.Remove(osa)
		if c.Err() != nil {
			return c.Err()
		}
		return fmt.Errorf("Videon muunnos ei onnistunut: %s", strings.TrimSpace(v.String()))
	}
	return os.Rename(osa, ulos)
}

type tehtava struct {
	nimi  string
	paino float64
	tee   func(ed func(float64)) error
}

func (o *ohjelma) aloita(q pyynto) (any, error) {
	j, p, err := o.projekti()
	if err != nil {
		return nil, err
	}
	k := p.Kerrat[q.Pvm]
	if q.Pvm == "" || k == nil {
		return nil, errors.New("Täytä ensin viikon tiedot.")
	}
	if !k.Sumennus {
		return nil, errors.New("Vahvista ensin, että ihmiset ja rekisterikilvet on sumennettu.")
	}
	if strings.TrimSpace(k.Vaihe) == "" {
		return nil, errors.New("Työvaihe puuttuu.")
	}
	if k.Kierros != "" && !ytMuoto.MatchString(k.Kierros) {
		return nil, errors.New("YouTube-linkki ei ole oikeaa muotoa.")
	}
	kt := tarkista(kertakansio(j, q.Pvm))
	yht := 0
	for _, x := range kt {
		if len(x.Virhe) > 0 {
			return nil, errors.New(x.Nimi + ": " + x.Virhe[0])
		}
		yht += len(x.kelvot())
	}
	if yht == 0 {
		return nil, errors.New("Kansioissa ei ole vielä julkaistavia tiedostoja.")
	}
	o.kaynnista("tee", q.Pvm, func(c context.Context) error { return o.teeKerta(c, j, p, q.Pvm, kt) })
	return true, nil
}

// Ajaa pitkän työn taustalla. Mac ei mene lepotilaan työn aikana, jos kansi on auki.
func (o *ohjelma) kaynnista(laji, pvm string, f func(context.Context) error) {
	c, x := context.WithCancel(context.Background())
	t := &o.tyo
	t.l.Lock()
	t.kay, t.Laji, t.Pvm, t.Teksti, t.Osuus, t.Virhe, t.Loppui, t.x = true, laji, pvm, "Aloitetaan", 0, "", "", x
	t.l.Unlock()
	if runtime.GOOS == "darwin" {
		k := exec.CommandContext(c, "/usr/bin/caffeinate", "-i", "-w", strconv.Itoa(os.Getpid()))
		if k.Start() == nil {
			go k.Wait()
		}
	}
	go func() {
		var err error
		func() {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("Ohjelmassa tapahtui virhe: %v", r)
				}
			}()
			err = f(c)
		}()
		x()
		t.l.Lock()
		defer t.l.Unlock()
		t.kay = false
		switch {
		case err == nil:
			t.Loppui, t.Osuus = "valmis", 1
		case errors.Is(err, context.Canceled):
			t.Loppui = "keskeytetty"
		default:
			t.Loppui, t.Virhe = "virhe", err.Error()
		}
	}()
}

func (o *ohjelma) teeKerta(c context.Context, juuri string, p *Projekti, pvm string, kt []kansioTila) error {
	k := p.Kerrat[pvm]
	lahde, siv := kertakansio(juuri, pvm), filepath.Join(juuri, "03_SIVUSTO")
	kats := filepath.Join(siv, "katselu")
	vuosi, vko := viikko(pvm)
	asiakas := fmt.Sprintf("%s Viikko %d", pvm, vko)
	kan := map[string][]tiedosto{}
	for i := range kt {
		kan[kt[i].Id] = kt[i].kelvot()
	}
	vanhat := k.Tehdyt
	if vanhat == nil {
		vanhat = map[string]string{}
	}
	uudet := map[string]string{}
	crcVanhat := map[string]map[string]any{}
	for _, f := range k.Lataus {
		if s, ok := f["lataus"].(string); ok {
			crcVanhat[s] = f
		}
	}
	merkki := func(kn string, f tiedosto, lisa ...any) string {
		return fmt.Sprint(kn, "/", f.Nimi, " ", f.Koko, " ", f.Aika, " ", lisa)
	}
	onJo := func(avain, m string, polut ...string) bool {
		uudet[avain] = m
		if vanhat[avain] != m {
			return false
		}
		for _, x := range polut {
			if _, err := os.Stat(x); err != nil {
				return false
			}
		}
		return true
	}
	seis := func() error { return c.Err() }
	var teht []tehtava
	lisaa := func(n string, w float64, f func(ed func(float64)) error) { teht = append(teht, tehtava{n, w, f}) }
	kerta := map[string]any{"viikko": vko, "vuosi": vuosi, "pvm": pvm, "vaihe": strings.TrimSpace(k.Vaihe), "valmius": k.Valmius, "saa": strings.TrimSpace(k.Saa), "drone360": nil}
	kid := fmt.Sprintf("viikko-%02d-%d", vko, vuosi)
	for d := range p.Kerrat {
		if y, v := viikko(d); d < pvm && y == vuosi && v == vko {
			kid += "-" + pvm[8:]
			break
		}
	}
	kerta["id"] = kid
	var lat []map[string]any
	var latL sync.Mutex

	// Kuvasta kolme kokoa sivulle
	kuvakoot := func(m *image.RGBA, nimi string) error {
		for _, w := range []int{2048, 1200, 600} {
			m = pienenna(m, w)
			if err := tallennaJpg(m, filepath.Join(kats, "kuvat", fmt.Sprintf("%s_%d.jpg", nimi, w)), 82); err != nil {
				return err
			}
		}
		return nil
	}
	kuvapolut := func(n string) []string {
		return []string{filepath.Join(kats, "kuvat", n+"_600.jpg"), filepath.Join(kats, "kuvat", n+"_1200.jpg"), filepath.Join(kats, "kuvat", n+"_2048.jpg")}
	}
	// Asiakkaan ladattava kopio ja sen tarkistussumma
	lataus := func(kn, alik string, f tiedosto, nimi, esi, polku string) {
		pa := strings.ToLower(filepath.Ext(f.Nimi))
		muunna := pa == ".heic" || pa == ".tif" || pa == ".tiff"
		if muunna || pa == ".jpeg" {
			pa = ".jpg"
		}
		rel := "aineisto/" + asiakas + "/" + alik + "/" + p.Tunnus + "_" + pvm + "_" + nimi + pa
		ulos := filepath.Join(siv, filepath.FromSlash(rel))
		x := map[string]any{"kansio": pvm + "-" + alik, "nimi": filepath.Base(ulos), "pvm": pvm, "lataus": rel, "esi": esi}
		if polku != "" {
			x["polku"] = polku
		}
		lat = append(lat, x)
		if v := crcVanhat[rel]; onJo("lataus "+rel, merkki(kn, f), ulos) && v != nil && v["crc"] != nil {
			x["koko"], x["crc"] = v["koko"], v["crc"]
			return
		}
		lisaa("Kopioidaan "+x["nimi"].(string), 1+float64(f.Koko)/2e8, func(ed func(float64)) error {
			os.MkdirAll(filepath.Dir(ulos), 0o755)
			l := filepath.Join(lahde, kn, f.Nimi)
			if muunna {
				m, err := avaaKuva(l)
				if err != nil {
					return err
				}
				if err = tallennaJpg(m, ulos, 93); err != nil {
					return err
				}
				l = ""
			}
			n, s, err := kopioi(c, l, ulos)
			latL.Lock()
			x["koko"], x["crc"] = n, s
			latL.Unlock()
			return err
		})
	}

	// Kuvat
	kansiEhd := map[string]string{}
	for _, y := range [][3]string{{"04_DRONEKUVAT", "ilma", "Ilmakuvat"}, {"06_VALOKUVAT", "valo", "Valokuvat"}} {
		l := []string{}
		for i, f := range kan[y[0]] {
			n := fmt.Sprintf("%s_%s_%02d", pvm, y[1], i+1)
			l = append(l, n)
			kansiEhd[y[0]+"/"+f.Nimi] = n
			if !onJo("kuva "+n, merkki(y[0], f), kuvapolut(n)...) {
				lisaa(fmt.Sprintf("%s %d / %d", y[2], i+1, len(kan[y[0]])), 2, func(ed func(float64)) error {
					m, err := avaaKuva(filepath.Join(lahde, y[0], f.Nimi))
					if err != nil {
						return fmt.Errorf("%s: %w", f.Nimi, err)
					}
					return kuvakoot(m, n)
				})
			}
			sana := map[string]string{"ilma": "ilmakuva", "valo": "valokuva"}[y[1]]
			lataus(y[0], y[2], f, fmt.Sprintf("%s_%02d", sana, i+1), "kuvat/"+n+"_600.jpg", "kuvat/"+n+"_2048.jpg")
		}
		if y[1] == "ilma" {
			kerta["kuvat"] = l
		} else {
			kerta["valokuvat"] = l
		}
	}
	// Dronen 360-kuva
	pano := pvm + "_360"
	if l := kan["03_DRONE360"]; len(l) == 1 {
		f := l[0]
		koot := tahkonKoot(f.W)
		td := filepath.Join(kats, "tiilet", pvm)
		kerta["drone360"] = map[string]any{"tiilet": "tiilet/" + pvm, "tasot": koot, "tiili": TIILI, "esi": "tiilet/" + pvm + "/esi.jpg", "alku": k.Alku360}
		tiil := onJo("tiilet", merkki("03", f), filepath.Join(td, fmt.Sprint(len(koot)-1), "d", "0", "0.jpg"))
		esi := onJo("esi360", merkki("03", f, k.Alku360), append(kuvapolut(pano), filepath.Join(td, "esi.jpg"))...)
		if !tiil || !esi {
			lisaa("Dronen 360-kuva", 14, func(ed func(float64)) error {
				m, err := avaaKuva(filepath.Join(lahde, "03_DRONE360", f.Nimi))
				if err != nil {
					return err
				}
				e := nakyma(m, k.Alku360, 2048, 1366)
				if err = kuvakoot(e, pano); err != nil {
					return err
				}
				if err = tallennaJpg(nakyma(m, k.Alku360, 1600, 900), filepath.Join(td, "esi.jpg"), 78); err != nil || tiil {
					return err
				}
				vanha, _ := filepath.Glob(filepath.Join(td, "[0-9]"))
				for _, x := range vanha {
					os.RemoveAll(x)
				}
				_, err = teeTiilet(m, td, seis, ed)
				return err
			})
		}
		lataus("03_DRONE360", "360-kuvat", f, "drone360", "kuvat/"+pano+"_600.jpg", "kuvat/"+pano+"_2048.jpg")
	}
	// Muut 360-kuvat: toistaiseksi vain ladattaviksi
	for _, y := range [][2]string{{"01_360_KUVAT", "sisa360"}, {"09_360_PIHA", "piha360"}} {
		for i, f := range kan[y[0]] {
			n := fmt.Sprintf("%s_%s_%02d", pvm, y[1], i+1)
			if !onJo("kuva "+n, merkki(y[0], f), kuvapolut(n)...) {
				lisaa("360-kuva "+f.Nimi, 3, func(ed func(float64)) error {
					m, err := avaaKuva(filepath.Join(lahde, y[0], f.Nimi))
					if err != nil {
						return err
					}
					return kuvakoot(m, n)
				})
			}
			lataus(y[0], "360-kuvat", f, fmt.Sprintf("%s_%02d", y[1], i+1), "kuvat/"+n+"_600.jpg", "kuvat/"+n+"_2048.jpg")
		}
	}
	// Videot
	for _, y := range [][5]string{{"05_DRONEVIDEOT", "drone", "Dronevideot", "dronevideo", k.Video}, {"08_FPV_VIDEOT", "fpv", "FPV-videot", "fpv", k.Fpv}, {"02_360_VIDEOT", "360v", "360-videot", "360video", ""}} {
		l := kan[y[0]]
		nayta := slices.IndexFunc(l, func(f tiedosto) bool { return f.Nimi == y[4] })
		if nayta < 0 {
			nayta = 0
		}
		for i, f := range l {
			src := filepath.Join(lahde, y[0], f.Nimi)
			ku := fmt.Sprintf("%s_%s_%02d", pvm, y[1], i+1)
			if !onJo("ruutu "+ku, merkki(y[0], f), kuvapolut(ku)[0]) {
				lisaa("Videon "+f.Nimi+" pikkukuva", 1, func(ed func(float64)) error {
					d, err := kesto(src)
					if err != nil {
						return err
					}
					return aja(c, 0, ed, kuvapolut(ku)[0], "-ss", fmt.Sprintf("%.2f", d/3), "-i", src, "-frames:v", "1", "-vf", "scale=600:-2", "-f", "mjpeg", "-q:v", "4")
				})
			}
			if i == nayta && y[1] != "360v" {
				a, b := "video/"+pvm+"_"+y[1]+"_1080.mp4", "video/"+pvm+"_"+y[1]+"_720.mp4"
				kerta[map[string]string{"drone": "video", "fpv": "fpv"}[y[1]]] = map[string]any{"mp4": a, "kevyt": b}
				for _, z := range []struct {
					rel     string
					h, crf  int
					bv, buf string
				}{{a, 1080, 22, "8M", "16M"}, {b, 720, 24, "3M", "6M"}} {
					ulos := filepath.Join(kats, z.rel)
					if !onJo(z.rel, merkki(y[0], f), ulos) {
						lisaa(fmt.Sprintf("%s, %dp", map[string]string{"drone": "Dronevideo", "fpv": "FPV-video"}[y[1]], z.h), 6+float64(f.Koko)/1.5e7, func(ed func(float64)) error {
							d, err := kesto(src)
							if err != nil {
								return err
							}
							return aja(c, d, ed, ulos, "-i", src, "-map", "0:v:0", "-map", "0:a:0?", "-vf", fmt.Sprintf("scale=-2:'min(%d,ih)',format=yuv420p", z.h), "-c:v", "libx264", "-preset", "fast", "-crf", fmt.Sprint(z.crf), "-maxrate", z.bv, "-bufsize", z.buf, "-g", "60", "-c:a", "aac", "-b:a", "128k", "-ac", "2", "-map_metadata", "-1", "-movflags", "+faststart", "-f", "mp4")
						})
					}
				}
			}
			lataus(y[0], y[2], f, fmt.Sprintf("%s_%02d", y[3], i+1), "kuvat/"+ku+"_600.jpg", "")
		}
	}
	if m := ytMuoto.FindStringSubmatch(k.Kierros); m != nil {
		kerta["kierros"] = m[1]
	}
	// Avausvideo: oma herovideo kokonaan, tai kahdeksan sekuntia muusta videosta. Aina ilman ääntä.
	avausv := ""
	if l := kan[HERO]; k.Avaus == "uusi" && len(l) == 1 {
		avausv = "video/" + pvm + "_avaus.mp4"
		src, ulos := filepath.Join(lahde, HERO, l[0].Nimi), filepath.Join(kats, avausv)
		if !onJo("avaus", merkki(HERO, l[0]), ulos) {
			lisaa("Herovideo", 6, func(ed func(float64)) error {
				d, err := kesto(src)
				if err != nil {
					return err
				}
				return aja(c, d, ed, ulos, "-i", src, "-an", "-map", "0:v:0", "-vf", "scale=-2:'min(1080,ih)',format=yuv420p", "-c:v", "libx264", "-preset", "slow", "-crf", "24", "-maxrate", "4M", "-bufsize", "8M", "-map_metadata", "-1", "-movflags", "+faststart", "-f", "mp4")
			})
		}
	} else if k.Avaus == "uusi" {
		for _, kn := range []string{"05_DRONEVIDEOT", "08_FPV_VIDEOT"} {
			for _, f := range kan[kn] {
				if kn+"/"+f.Nimi != k.AvausVid {
					continue
				}
				avausv = "video/" + pvm + "_avaus.mp4"
				ulos := filepath.Join(kats, avausv)
				if !onJo("avaus", merkki(kn, f, k.AvausAlku), ulos) {
					lisaa("Avausvideo", 5, func(ed func(float64)) error {
						return aja(c, 8, ed, ulos, "-ss", fmt.Sprintf("%.2f", max(k.AvausAlku, 0)), "-t", "8", "-i", filepath.Join(lahde, kn, f.Nimi), "-an", "-map", "0:v:0", "-vf", "scale=-2:'min(720,ih)',fps=25,format=yuv420p", "-c:v", "libx264", "-preset", "slow", "-crf", "27", "-maxrate", "2M", "-bufsize", "4M", "-map_metadata", "-1", "-movflags", "+faststart", "-f", "mp4")
					})
				}
			}
		}
		if avausv == "" {
			return errors.New("Valitse dronevideo, josta avausvideo tehdään.")
		}
	}
	// Avauskuva
	kansi := kansiEhd[k.Kansi]
	for _, n := range []string{"04_DRONEKUVAT", "06_VALOKUVAT"} {
		if kansi == "" && len(kan[n]) > 0 {
			kansi = kansiEhd[n+"/"+kan[n][0].Nimi]
		}
	}
	if kansi == "" && kerta["drone360"] != nil {
		kansi = pano
	}
	if kansi == "" {
		return errors.New("Avauskuvaksi tarvitaan ainakin yksi ilmakuva, valokuva tai dronen 360-kuva.")
	}
	kerta["kansi"] = kansi
	for i, f := range kan["07_3D_MALLIT"] {
		lataus("07_3D_MALLIT", "3D-mallit", f, fmt.Sprintf("3d-malli_%02d", i+1), "kuvat/"+kansi+"_600.jpg", "")
	}

	// Tilan tarkistus ennen aloitusta
	var tarve int64
	for i := range kt {
		for _, f := range kt[i].kelvot() {
			tarve += f.Koko
		}
	}
	os.MkdirAll(siv, 0o755)
	if v := vapaana(siv); len(teht) > 0 && v > 0 && v < tarve*2+1e9 {
		return fmt.Errorf("Levyllä on liian vähän tilaa. Vapaana on %.1f Gt, tarvitaan noin %.1f Gt.", float64(v)/1e9, float64(tarve*2+1e9)/1e9)
	}
	// Kesken jäänyt työ ei saa jättää muistiin vanhaa tietoa tiedostoista, jotka tehdään uudelleen.
	jaa := map[string]string{}
	for a, m := range vanhat {
		if uudet[a] == m {
			jaa[a] = m
		}
	}
	k.Tehdyt, k.Kesken = jaa, true
	if err := tallennaJson(tiedostoPolku(juuri), p); err != nil {
		return err
	}
	var yht, tehty float64
	for _, t := range teht {
		yht += t.paino
	}
	for _, t := range teht {
		if err := seis(); err != nil {
			return err
		}
		ed := func(x float64) {
			o.tyo.l.Lock()
			o.tyo.Teksti, o.tyo.Osuus = t.nimi, (tehty+x*t.paino)/yht
			o.tyo.l.Unlock()
		}
		ed(0)
		if err := t.tee(ed); err != nil {
			return err
		}
		tehty += t.paino
	}
	o.l.Lock()
	defer o.l.Unlock()
	k.Tehdyt, k.Lataus, k.Sivulle, k.Avausv = uudet, lat, kerta, avausv
	k.Kesken = false
	k.Valmis = time.Now().Format("2006-01-02 15:04")
	if err := tallennaJson(tiedostoPolku(juuri), p); err != nil {
		return err
	}
	if err := kirjoitaSivusto(juuri, p); err != nil {
		return err
	}
	siivoa(siv, pvm, asiakas, kerta, lat, avausv)
	return nil
}

// Poistaa kansiosta 03_SIVUSTO tämän kuvauskerran aiemmat versiot, joita ei enää käytetä. Esimerkiksi vaihdettu, sumentamaton kuva ei saa jäädä jäljelle.
func siivoa(siv, pvm, asiakas string, kerta map[string]any, lat []map[string]any, avausv string) {
	on := map[string]bool{avausv: true}
	kuva := func(n string) {
		for _, w := range []string{"600", "1200", "2048"} {
			on["kuvat/"+n+"_"+w+".jpg"] = true
		}
	}
	kuva(kerta["kansi"].(string))
	for _, x := range []string{"kuvat", "valokuvat"} {
		l, _ := kerta[x].([]string)
		for _, n := range l {
			kuva(n)
		}
	}
	for _, x := range []string{"video", "fpv"} {
		if v, ok := kerta[x].(map[string]any); ok {
			on[v["mp4"].(string)], on[v["kevyt"].(string)] = true, true
		}
	}
	ladattavat := map[string]bool{}
	for _, f := range lat {
		ladattavat[f["lataus"].(string)] = true
		kuva(strings.TrimSuffix(strings.TrimPrefix(f["esi"].(string), "kuvat/"), "_600.jpg"))
	}
	kats := filepath.Join(siv, "katselu")
	for _, d := range []string{"kuvat", "video"} {
		l, _ := filepath.Glob(filepath.Join(kats, d, pvm+"_*"))
		for _, f := range l {
			if !on[d+"/"+filepath.Base(f)] {
				os.Remove(f)
			}
		}
	}
	if kerta["drone360"] == nil {
		os.RemoveAll(filepath.Join(kats, "tiilet", pvm))
	}
	filepath.WalkDir(filepath.Join(siv, "aineisto", asiakas), func(f string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if r, e := filepath.Rel(siv, f); e == nil && !ladattavat[filepath.ToSlash(r)] {
				os.Remove(f)
			}
		}
		return nil
	})
}

// Kopio tehdään aina uutena tiedostona. Macissa kopio ei vie levytilaa, kun levy tukee sitä. Tyhjä lähde: lasketaan vain summa.
func kopioi(c context.Context, a, b string) (int64, uint32, error) {
	if a != "" {
		os.Remove(b + ".osa")
		if runtime.GOOS == "darwin" {
			exec.CommandContext(c, "/bin/cp", "-c", a, b+".osa").Run()
		}
		i, e1 := os.Stat(a)
		k, e2 := os.Stat(b + ".osa")
		if e1 != nil {
			return 0, 0, e1
		}
		if e2 != nil || i.Size() != k.Size() {
			l, err := os.Open(a)
			if err != nil {
				return 0, 0, err
			}
			defer l.Close()
			u, err := os.Create(b + ".osa")
			if err != nil {
				return 0, 0, err
			}
			_, err = io.Copy(u, lukija{c, l})
			if e := u.Close(); err == nil {
				err = e
			}
			if err != nil {
				os.Remove(b + ".osa")
				return 0, 0, err
			}
		}
		os.Chmod(b+".osa", 0o644)
		if err := os.Rename(b+".osa", b); err != nil {
			return 0, 0, err
		}
	}
	f, err := os.Open(b)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	s := crc32.NewIEEE()
	n, err := io.Copy(s, lukija{c, f})
	return n, s.Sum32(), err
}

type lukija struct {
	c context.Context
	r io.Reader
}

func (l lukija) Read(b []byte) (int, error) {
	if err := l.c.Err(); err != nil {
		return 0, err
	}
	return l.r.Read(b)
}

// Kokoaa projekti.json-tiedoston kaikista näkyvistä kuvauskerroista
func kirjoitaSivusto(juuri string, p *Projekti) error {
	siv := filepath.Join(juuri, "03_SIVUSTO")
	var pv []string
	for d, k := range p.Kerrat {
		if k.Sivulle != nil {
			pv = append(pv, d)
		}
	}
	if len(pv) == 0 {
		return nil
	}
	slices.Sort(pv)
	kerrat, kans, tied, avaus := []any{}, []any{}, []any{}, ""
	for _, d := range pv {
		k := p.Kerrat[d]
		if k.Piilo {
			continue
		}
		kerrat = append(kerrat, k.Sivulle)
		if k.Avaus == "uusi" {
			avaus = k.Avausv
		} else if k.Avaus == "ei" {
			avaus = ""
		}
	}
	slices.Reverse(pv)
	for _, d := range pv {
		k := p.Kerrat[d]
		if k.Piilo {
			continue
		}
		_, v := viikko(d)
		kans = append(kans, map[string]any{"id": d, "nimi": fmt.Sprintf("%s Viikko %d", d, v), "yla": ""})
		on := map[string]bool{}
		for _, f := range k.Lataus {
			i := f["kansio"].(string)
			if !on[i] {
				on[i] = true
				kans = append(kans, map[string]any{"id": i, "nimi": strings.TrimPrefix(i, d+"-"), "yla": d})
			}
			tied = append(tied, f)
		}
	}
	tiedot := [][2]string{{"Tila", "Aktiivinen"}}
	for _, x := range [][2]string{{"Tilaaja", p.Tilaaja}, {"Dokumentointi alkoi", p.Alkoi}, {"Kuvausväli", p.Vali}, {"Sisältö", p.Sisalto}} {
		if strings.TrimSpace(x[1]) != "" {
			tiedot = append(tiedot, x)
		}
	}
	if err := kirjoitaJulkinen(siv, p, pv, tiedot); err != nil {
		return err
	}
	pr := map[string]any{"nimi": p.Nimi, "kuvaus": p.Kuvaus, "tiedot": tiedot}
	if avaus != "" {
		pr["avausvideo"] = avaus
	}
	return tallennaJson(filepath.Join(siv, "katselu", "projekti.json"), map[string]any{"projekti": pr, "kerrat": kerrat, "tiedostot": map[string]any{"kansiot": kans, "tiedostot": tied}})
}
func vapaana(p string) int64 { return vapaaTila(p) }
