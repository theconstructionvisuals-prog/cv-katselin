package main

// Julkinen osa: katselu/julkinen.json. Mukaan tulee vain se, mikä on erikseen sallittu sekä projektille että kuvauskerralle.
// Sisätilat, pohjakuvat, FPV- ja 360-videot, 3D-mallit ja ladattavat tiedostot eivät voi olla julkisia.

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

var JULKISET = []string{"ilmakuvat", "video", "drone360"}

// pv: näkyviin valmiit kuvauspäivät uusimmasta vanhimpaan
func kirjoitaJulkinen(siv string, p *Projekti, pv []string, tiedot [][2]string) error {
	kohde := filepath.Join(siv, "katselu", "julkinen.json")
	kerrat, luettelo, avaus := []any{}, []string{}, ""
	kuva := func(n string) {
		for _, w := range []string{"600", "1200", "2048"} {
			if f := "kuvat/" + n + "_" + w + ".jpg"; !slices.Contains(luettelo, f) {
				luettelo = append(luettelo, f)
			}
		}
	}
	for _, d := range slices.Backward(pv) { // vanhimmasta uusimpaan
		k := p.Kerrat[d]
		if k.Piilo || !k.Julki {
			continue
		}
		var s struct {
			Id, Pvm, Vaihe         string
			Viikko, Vuosi, Valmius int
			Kansi                  string
			Kuvat                  []string
			Video                  map[string]string
			Drone360               map[string]any
		}
		b, err := json.Marshal(k.Sivulle)
		if err == nil {
			err = json.Unmarshal(b, &s)
		}
		if err != nil {
			return err
		}
		x := map[string]any{"id": s.Id, "pvm": s.Pvm, "vaihe": s.Vaihe, "viikko": s.Viikko, "vuosi": s.Vuosi, "valmius": s.Valmius, "saa": "", "kuvat": []string{}, "drone360": nil}
		kansi := ""
		if p.Julki["drone360"] && s.Drone360 != nil {
			kansi = d + "_360"
			x["drone360"] = s.Drone360
			luettelo = append(luettelo, "tiilet/"+d)
		}
		if p.Julki["ilmakuvat"] && len(s.Kuvat) > 0 {
			kansi = s.Kuvat[0]
			if slices.Contains(s.Kuvat, s.Kansi) {
				kansi = s.Kansi
			}
			x["kuvat"] = s.Kuvat
			for _, n := range s.Kuvat {
				kuva(n)
			}
		}
		if kansi == "" { // ilman julkista kuvaa viikkoa ei voi näyttää
			continue
		}
		x["kansi"] = kansi
		kuva(kansi)
		if p.Julki["video"] {
			if s.Video != nil {
				x["video"] = s.Video
				luettelo = append(luettelo, s.Video["mp4"], s.Video["kevyt"])
			}
			if k.Avaus == "uusi" {
				avaus = k.Avausv
			} else if k.Avaus == "ei" {
				avaus = ""
			}
		}
		kerrat = append(kerrat, x)
	}
	if len(kerrat) == 0 {
		if err := os.Remove(kohde); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	pr := map[string]any{"nimi": p.Nimi, "kuvaus": p.Kuvaus, "tiedot": tiedot}
	if avaus != "" {
		pr["avausvideo"] = avaus
		luettelo = append(luettelo, avaus)
	}
	return tallennaJson(kohde, map[string]any{"projekti": pr, "kerrat": kerrat, "tiedostot": map[string]any{"kansiot": []any{}, "tiedostot": []any{}}, "julkiset": luettelo})
}

func (o *ohjelma) julkista(q pyynto) (any, error) {
	j, p, err := o.projekti()
	if err != nil {
		return nil, err
	}
	k := p.Kerrat[q.Pvm]
	if k == nil {
		return nil, errors.New("Kuvauskertaa ei löydy.")
	}
	k.Julki = q.Julkinen
	if err = tallennaJson(tiedostoPolku(j), p); err == nil {
		err = kirjoitaSivusto(j, p)
	}
	return o.tila(), err
}
