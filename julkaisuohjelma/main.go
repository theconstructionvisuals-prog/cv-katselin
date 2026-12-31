// Construction Visuals – julkaisuohjelma. Toimii omalla koneella, käyttöliittymä aukeaa selaimeen.
// Alkuperäisiä ja julkaistavia tiedostoja vain luetaan. Ohjelma kirjoittaa projektin kansioihin 00_PROJEKTI/julkaisu.json ja 03_SIVUSTO.
package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

//go:embed web
var web embed.FS

const VERSIO = "0.2"

type kaynnissa struct {
	Osoite, Avain, Versio string
	Pid                   int
}

func tukikansio() string {
	if k := os.Getenv("CV_TUKI"); k != "" {
		return k
	}
	k, err := os.UserConfigDir()
	if err != nil {
		k = os.TempDir()
	}
	return filepath.Join(k, "Construction Visuals Julkaisu")
}

func elossa(k kaynnissa) bool {
	c := http.Client{Timeout: 700 * time.Millisecond}
	r, err := c.Get("http://" + k.Osoite + "/elossa")
	if err != nil {
		return false
	}
	defer r.Body.Close()
	return r.StatusCode == 200 && r.Header.Get("X-CV") == VERSIO
}
func lueTila(p string) (k kaynnissa, ok bool) {
	b, err := os.ReadFile(p)
	return k, err == nil && json.Unmarshal(b, &k) == nil && k.Osoite != ""
}
func avaa(kohde string) {
	if os.Getenv("CV_EI_AVAA") == "" && runtime.GOOS == "darwin" {
		exec.Command("/usr/bin/open", kohde).Run()
	}
}

// Kaksoisnapsautus käynnistää tämän osan: se herättää varsinaisen ohjelman ja avaa selaimen.
func main() {
	tuki := tukikansio()
	os.MkdirAll(tuki, 0o700)
	tila := filepath.Join(tuki, "kaynnissa.json")
	if len(os.Args) > 1 && os.Args[1] == "--palvelin" {
		palvelin(tila)
		return
	}
	k, ok := lueTila(tila)
	if !ok || !elossa(k) {
		os.Remove(tila)
		oma, err := os.Executable()
		if err != nil {
			log.Fatal(err)
		}
		loki, _ := os.Create(filepath.Join(tuki, "loki.txt"))
		c := exec.Command(oma, "--palvelin")
		c.Stdout, c.Stderr = loki, loki
		c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := c.Start(); err != nil {
			log.Fatal(err)
		}
		for i := 0; i < 100; i++ {
			time.Sleep(100 * time.Millisecond)
			if k, ok = lueTila(tila); ok && elossa(k) {
				break
			}
		}
	}
	avaa("http://" + k.Osoite + "/?avain=" + k.Avain)
}

var auki atomic.Int32
var viimeksi atomic.Int64

func palvelin(tila string) {
	b := make([]byte, 24)
	rand.Read(b)
	avain := hex.EncodeToString(b)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	osoite := l.Addr().String()
	o := luoOhjelma()
	s := &http.Server{Handler: vartija(osoite, avain, o.reitit())}
	j, _ := json.Marshal(kaynnissa{osoite, avain, VERSIO, os.Getpid()})
	if err := os.WriteFile(tila, j, 0o600); err != nil {
		log.Fatal(err)
	}
	viimeksi.Store(time.Now().Unix())
	// Kun ikkuna on suljettu eikä työ ole kesken, ohjelma sammuu itse.
	go func() {
		for range time.Tick(2 * time.Second) {
			if auki.Load() > 0 || o.tyo.kaynnissa() {
				viimeksi.Store(time.Now().Unix())
			} else if time.Now().Unix()-viimeksi.Load() > 45 && os.Getenv("CV_EI_SAMMU") == "" {
				c, x := context.WithTimeout(context.Background(), time.Second)
				s.Shutdown(c)
				x()
				if k, ok := lueTila(tila); ok && k.Pid == os.Getpid() {
					os.Remove(tila)
				}
				os.Exit(0)
			}
		}
	}()
	fmt.Println("valmis", osoite)
	log.Fatal(s.Serve(l))
}

// Vain tämän koneen selain, joka on avattu ohjelmasta, pääsee sisään.
func vartija(osoite, avain string, sisa http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != osoite {
			http.Error(w, "403", 403)
			return
		}
		if r.URL.Path == "/elossa" {
			w.Header().Set("X-CV", VERSIO)
			return
		}
		if r.URL.Path == "/" && r.URL.Query().Get("avain") == avain {
			http.SetCookie(w, &http.Cookie{Name: "cvj", Value: avain, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", 303)
			return
		}
		c, err := r.Cookie("cvj")
		if err != nil || c.Value != avain {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(403)
			fmt.Fprint(w, "<meta charset=utf-8><p style='font:18px sans-serif;margin:40px'>Avaa Julkaisuohjelma uudelleen kaksoisnapsauttamalla sitä.</p>")
			return
		}
		if r.Method == "POST" {
			if og := r.Header.Get("Origin"); og != "http://"+osoite || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
				http.Error(w, "403", 403)
				return
			}
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		sisa.ServeHTTP(w, r)
	})
}
