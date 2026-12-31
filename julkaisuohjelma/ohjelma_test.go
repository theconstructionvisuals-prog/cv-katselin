package main

import "testing"

func TestViikko(t *testing.T) {
	for d, o := range map[string][2]int{"2026-12-29": {2026, 53}, "2027-01-01": {2026, 53}, "2027-01-04": {2027, 1}, "2026-01-12": {2026, 3}} {
		if v, k := viikko(d); v != o[0] || k != o[1] {
			t.Errorf("%s: %d/%d", d, k, v)
		}
	}
}
func TestYoutube(t *testing.T) {
	for l, o := range map[string]bool{"https://youtu.be/Nkx3EGLzaS0": true, "https://www.youtube.com/watch?v=Nkx3EGLzaS0&t=3s": true, "https://youtu.be/Nkx3EGLzaS0?si=abc": true, "http://esim.fi": false, "https://youtu.be/lyhyt": false} {
		if ytMuoto.MatchString(l) != o {
			t.Error(l)
		}
	}
}
