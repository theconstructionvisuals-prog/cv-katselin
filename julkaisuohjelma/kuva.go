package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

func rinnan(n int, f func(a, b int)) {
	t := runtime.NumCPU()
	if t > n {
		t = n
	}
	var w sync.WaitGroup
	for i := 0; i < t; i++ {
		w.Add(1)
		go func(a, b int) { defer w.Done(); f(a, b) }(i*n/t, (i+1)*n/t)
	}
	w.Wait()
}

// Väriprofiili ja kuvan suunta luetaan tiedoston alusta.
func otsikko(p string) (suunta int, outoVari bool) {
	suunta = 1
	f, err := os.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	r := bufio.NewReader(f)
	var a [4]byte
	if _, err = io.ReadFull(r, a[:2]); err != nil || a[0] != 0xff || a[1] != 0xd8 {
		return
	}
	for {
		if _, err = io.ReadFull(r, a[:]); err != nil || a[0] != 0xff || a[1] == 0xda {
			return
		}
		n := int(a[2])<<8 | int(a[3])
		if n < 2 {
			return
		}
		d := make([]byte, n-2)
		if _, err = io.ReadFull(r, d); err != nil {
			return
		}
		if a[1] == 0xe1 && bytes.HasPrefix(d, []byte("Exif\x00\x00")) {
			if s := exifSuunta(d[6:]); s > 0 {
				suunta = s
			}
		}
		if a[1] == 0xe2 && bytes.HasPrefix(d, []byte("ICC_PROFILE")) {
			t := strings.ToLower(string(bytes.ReplaceAll(d, []byte{0}, nil)))
			for _, x := range []string{"display p3", "adobe rgb", "prophoto", "rommrgb", "rec. 2020", "bt.2020"} {
				outoVari = outoVari || strings.Contains(t, x)
			}
		}
	}
}
func exifSuunta(d []byte) int {
	if len(d) < 8 {
		return 0
	}
	var e binary.ByteOrder = binary.BigEndian
	if d[0] == 'I' {
		e = binary.LittleEndian
	}
	o := int(e.Uint32(d[4:]))
	if o < 8 || o+2 > len(d) {
		return 0
	}
	for i, n := 0, int(e.Uint16(d[o:])); i < n && o+14+i*12 <= len(d); i++ {
		if k := o + 2 + i*12; e.Uint16(d[k:]) == 0x0112 {
			if s := int(e.Uint16(d[k+8:])); s >= 1 && s <= 8 {
				return s
			}
		}
	}
	return 0
}

// sips on Macin oma kuvatyökalu. Sillä avataan HEIC- ja TIFF-kuvat ja muutetaan laajat väriavaruudet selaimelle sopiviksi.
func sips(p string) (string, error) {
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("kuvamuotoa ei voi avata tällä koneella")
	}
	t, err := os.CreateTemp("", "cv-*.jpg")
	if err != nil {
		return "", err
	}
	t.Close()
	o, err := exec.Command("/usr/bin/sips", "-s", "format", "jpeg", "-s", "formatOptions", "96", "-m", "/System/Library/ColorSync/Profiles/sRGB Profile.icc", p, "--out", t.Name()).CombinedOutput()
	if err != nil {
		os.Remove(t.Name())
		return "", fmt.Errorf("kuvaa ei voitu avata: %s", strings.TrimSpace(string(o)))
	}
	return t.Name(), nil
}
func suoraan(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".jpg", ".jpeg", ".png":
		return true
	}
	return false
}

// Kuvan koko ilman koko kuvan avaamista.
func mitat(p string) (int, int, error) {
	if suoraan(p) {
		f, err := os.Open(p)
		if err != nil {
			return 0, 0, err
		}
		defer f.Close()
		c, _, err := image.DecodeConfig(bufio.NewReader(f))
		return c.Width, c.Height, err
	}
	if runtime.GOOS != "darwin" {
		return 0, 0, fmt.Errorf("tuntematon kuvamuoto")
	}
	o, err := exec.Command("/usr/bin/sips", "-g", "pixelWidth", "-g", "pixelHeight", p).Output()
	if err != nil {
		return 0, 0, err
	}
	var w, h int
	for _, r := range strings.Split(string(o), "\n") {
		fmt.Sscanf(strings.TrimSpace(r), "pixelWidth: %d", &w)
		fmt.Sscanf(strings.TrimSpace(r), "pixelHeight: %d", &h)
	}
	if w == 0 || h == 0 {
		return 0, 0, fmt.Errorf("kuvaa ei voitu avata")
	}
	return w, h, nil
}

func avaaKuva(p string) (*image.RGBA, error) {
	s, outo := otsikko(p)
	if !suoraan(p) || outo {
		t, err := sips(p)
		if err == nil {
			defer os.Remove(t)
			p = t
			s, _ = otsikko(p)
		} else if !suoraan(p) {
			return nil, err
		}
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	m, _, err := image.Decode(bufio.NewReaderSize(f, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("kuvaa ei voitu avata: %w", err)
	}
	b := m.Bounds()
	r := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	rinnan(b.Dy(), func(y0, y1 int) {
		k := image.Rect(0, y0, b.Dx(), y1)
		draw.Draw(r, k, image.White, image.Point{}, draw.Src)
		draw.Draw(r, k, m, b.Min.Add(image.Pt(0, y0)), draw.Over)
	})
	return kaanna(r, s), nil
}
func kaanna(m *image.RGBA, s int) *image.RGBA {
	if s <= 1 {
		return m
	}
	w, h := m.Rect.Dx(), m.Rect.Dy()
	W, H := w, h
	if s >= 5 {
		W, H = h, w
	}
	u := image.NewRGBA(image.Rect(0, 0, W, H))
	rinnan(H, func(a, b int) {
		for y := a; y < b; y++ {
			for x := 0; x < W; x++ {
				var i, j int
				switch s {
				case 2:
					i, j = w-1-x, y
				case 3:
					i, j = w-1-x, h-1-y
				case 4:
					i, j = x, h-1-y
				case 5:
					i, j = y, x
				case 6:
					i, j = y, h-1-x
				case 7:
					i, j = w-1-y, h-1-x
				case 8:
					i, j = w-1-y, x
				}
				copy(u.Pix[y*u.Stride+x*4:][:4], m.Pix[j*m.Stride+i*4:][:4])
			}
		}
	})
	return u
}

// Pienennys pinta-alan keskiarvona, vaaka ja pysty erikseen. Kuvaa ei koskaan suurenneta.
func pienenna(m *image.RGBA, W int) *image.RGBA {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	if W >= w {
		return m
	}
	H := int(math.Round(float64(h) * float64(W) / float64(w)))
	if H < 1 {
		H = 1
	}
	type osa struct {
		a int
		p []float32
	}
	painot := func(n, N int) []osa {
		l := make([]osa, N)
		k := float64(n) / float64(N)
		for i := range l {
			a, b := float64(i)*k, float64(i+1)*k
			o := osa{a: int(a)}
			for x := int(a); float64(x) < b-1e-9 && x < n; x++ {
				o.p = append(o.p, float32((math.Min(b, float64(x+1))-math.Max(a, float64(x)))/k))
			}
			l[i] = o
		}
		return l
	}
	px, py := painot(w, W), painot(h, H)
	v := make([]float32, W*h*3)
	rinnan(h, func(a, b int) {
		for y := a; y < b; y++ {
			r := m.Pix[y*m.Stride:]
			for x, o := range px {
				var s [3]float32
				for i, p := range o.p {
					q := r[(o.a+i)*4:]
					s[0] += p * float32(q[0])
					s[1] += p * float32(q[1])
					s[2] += p * float32(q[2])
				}
				copy(v[(y*W+x)*3:], s[:])
			}
		}
	})
	u := image.NewRGBA(image.Rect(0, 0, W, H))
	rinnan(H, func(a, b int) {
		rivi := make([]float32, W*3)
		for y := a; y < b; y++ {
			clear(rivi)
			for i, p := range py[y].p {
				for x, q := range v[(py[y].a+i)*W*3:][:W*3] {
					rivi[x] += p * q
				}
			}
			for x := 0; x < W; x++ {
				d := u.Pix[y*u.Stride+x*4:]
				d[0], d[1], d[2], d[3] = tavu(rivi[x*3]), tavu(rivi[x*3+1]), tavu(rivi[x*3+2]), 255
			}
		}
	})
	return u
}
func tavu(f float32) uint8 {
	if f <= 0 {
		return 0
	}
	if f >= 254.5 {
		return 255
	}
	return uint8(f + .5)
}

// Tallennus väliaikaisnimellä, jotta kesken jäänyt tiedosto ei koskaan näytä valmiilta.
func tallennaJpg(m image.Image, p string, laatu int) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.Create(p + ".osa")
	if err != nil {
		return err
	}
	b := bufio.NewWriterSize(f, 1<<18)
	err = jpeg.Encode(b, m, &jpeg.Options{Quality: laatu})
	if e := b.Flush(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(p + ".osa")
		return err
	}
	return os.Rename(p+".osa", p)
}

// ---- 360-kuva
const TIILI = 1152

// Näyte panoraamasta suuntaan (lon, lat). Neljän pisteen kuutiollinen suodatus, reuna jatkuu vastakkaiselta puolelta.
func nayte(m *image.RGBA, lon, lat float64, d []byte) {
	W, H := m.Rect.Dx(), m.Rect.Dy()
	x, y := (lon/(2*math.Pi)+.5)*float64(W)-.5, (.5-lat/math.Pi)*float64(H)-.5
	x0, y0 := math.Floor(x), math.Floor(y)
	kx, ky := kuutio(float32(x-x0)), kuutio(float32(y-y0))
	var s [3]float32
	for j := 0; j < 4; j++ {
		yy := min(max(int(y0)-1+j, 0), H-1)
		var r [3]float32
		for i := 0; i < 4; i++ {
			xx := (int(x0) - 1 + i + W) % W
			q := m.Pix[yy*m.Stride+xx*4:][:3]
			r[0] += kx[i] * float32(q[0])
			r[1] += kx[i] * float32(q[1])
			r[2] += kx[i] * float32(q[2])
		}
		s[0] += ky[j] * r[0]
		s[1] += ky[j] * r[1]
		s[2] += ky[j] * r[2]
	}
	d[0], d[1], d[2], d[3] = tavu(s[0]), tavu(s[1]), tavu(s[2]), 255
}
func kuutio(t float32) [4]float32 {
	return [4]float32{((-.5*t+1)*t - .5) * t, (1.5*t-2.5)*t*t + 1, ((-1.5*t+2)*t + .5) * t, (.5*t - .5) * t * t}
}

func tahkonKoot(W int) []int {
	k := []int{576}
	for float64(k[len(k)-1]) < float64(W)/math.Pi*.94 {
		k = append(k, k[len(k)-1]*2)
	}
	return k
}

// Kuutiotahkot tiiliksi Marzipanon järjestyksessä: taso / tahko / rivi / sarake.
func teeTiilet(m *image.RGBA, ulos string, seis func() error, edistys func(float64)) ([]int, error) {
	koot := tahkonKoot(m.Rect.Dx())
	n := koot[len(koot)-1]
	for fi, f := range "fblrud" {
		if err := seis(); err != nil {
			return nil, err
		}
		t := image.NewRGBA(image.Rect(0, 0, n, n))
		rinnan(n, func(a, b int) {
			for y := a; y < b; y++ {
				v := (float64(y)+.5)/float64(n)*2 - 1
				for x := 0; x < n; x++ {
					u := (float64(x)+.5)/float64(n)*2 - 1
					var o, yl, e float64
					switch f {
					case 'f':
						o, yl, e = u, -v, 1
					case 'r':
						o, yl, e = 1, -v, -u
					case 'b':
						o, yl, e = -u, -v, -1
					case 'l':
						o, yl, e = -1, -v, u
					case 'u':
						o, yl, e = u, 1, v
					case 'd':
						o, yl, e = u, -1, -v
					}
					nayte(m, math.Atan2(o, e), math.Atan2(yl, math.Hypot(o, e)), t.Pix[y*t.Stride+x*4:])
				}
			}
		})
		for z := len(koot) - 1; z >= 0; z-- {
			t = pienenna(t, koot[z])
			s := min(TIILI, koot[z])
			var w sync.WaitGroup
			var virhe error
			var l sync.Mutex
			portti := make(chan bool, runtime.NumCPU())
			for y := 0; y < koot[z]/s; y++ {
				for x := 0; x < koot[z]/s; x++ {
					w.Add(1)
					portti <- true
					go func() {
						defer func() { <-portti; w.Done() }()
						if e := tallennaJpg(t.SubImage(image.Rect(x*s, y*s, x*s+s, y*s+s)), filepath.Join(ulos, fmt.Sprint(z), string(f), fmt.Sprint(y), fmt.Sprintf("%d.jpg", x)), 84); e != nil {
							l.Lock()
							virhe = e
							l.Unlock()
						}
					}()
				}
			}
			w.Wait()
			if virhe != nil {
				return nil, virhe
			}
		}
		edistys(float64(fi+1) / 6)
	}
	return koot, nil
}

// Tavallinen kuva panoraamasta valittuun suuntaan: pysäytyskuva ennen kuin 360-kuva latautuu.
func nakyma(m *image.RGBA, alku float64, W, H int) *image.RGBA {
	r := image.NewRGBA(image.Rect(0, 0, W, H))
	const pitch, fov = .12, 1.25
	k, sp, cp, a0 := math.Tan(fov/2), math.Sin(pitch), math.Cos(pitch), alku*math.Pi/180
	rinnan(H, func(a, b int) {
		for y := a; y < b; y++ {
			v := (1 - 2*(float64(y)+.5)/float64(H)) * k
			for x := 0; x < W; x++ {
				u := (2*(float64(x)+.5)/float64(W) - 1) * k * float64(W) / float64(H)
				// Marzipanossa positiivinen kallistus katsoo alas
				yl, e := v*cp-sp, cp+v*sp
				lon := math.Atan2(u, e) + a0
				lon = math.Mod(lon+3*math.Pi, 2*math.Pi) - math.Pi
				nayte(m, lon, math.Atan2(yl, math.Hypot(u, e)), r.Pix[y*r.Stride+x*4:])
			}
		}
	})
	return r
}
