package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/png"
	"math"
	"testing"
)

func TestDeprojeterDefaitProjeter(t *testing.T) {
	if lon, lat := deprojeter(projeter(7.75, 48.58)); math.Abs(lon-7.75) > 1e-9 || math.Abs(lat-48.58) > 1e-9 {
		t.Errorf("%f, %f", lon, lat)
	}
}

func TestLeTerrainSeProlongeLaOuRienNEstMesure(t *testing.T) {
	// Trois pixels de large : 100 m, puis rien, puis rien.
	var brut bytes.Buffer
	for range finesse {
		for x := range 3 * finesse {
			m := float32(-99999)
			if x < finesse {
				m = 100
			}
			_ = binary.Write(&brut, binary.LittleEndian, m)
		}
	}
	if m := resumer(brut.Bytes(), 3, 1); m[0] != 100 || m[1] != 100 || m[2] != 100 {
		t.Errorf("%v", m)
	}
}

func TestLeSolDUneVilleEstPlat(t *testing.T) {
	const n = 41 // un pixel par unité, de -20 à 20
	pente := terrain{cadre: cadre{-20, -20, 20, 20}, large: n, haut: n, metres: make([]float64, n*n)}
	for i := range pente.metres {
		pente.metres[i] = float64(i%n) * 10
	}
	pente.aplanir(0, 0)
	en := func(x, z int) float64 { return pente.metres[(z+20)*n+x+20] }
	if math.Abs(en(-3, 0)-200) > 1e-9 || math.Abs(en(3, 0)-200) > 1e-9 || math.Abs(en(0, 2)-200) > 1e-9 {
		t.Errorf("sous la ville : %v, %v, %v", en(-3, 0), en(3, 0), en(0, 2))
	}
	if en(5, 0) != 250 || en(-10, 0) != 100 {
		t.Errorf("plus loin : %v, %v", en(5, 0), en(-10, 0))
	}
}

func TestLeGrisEstLaRacineDeLAltitude(t *testing.T) {
	brut, hauteur, err := terrain{large: 3, haut: 1, metres: []float64{0, 1000, 4000}}.dessiner()
	if err != nil {
		t.Fatal(err)
	}
	lu, err := png.Decode(bytes.NewReader(brut))
	if err != nil {
		t.Fatal(err)
	}
	if p := lu.(*image.Gray).Pix; p[0] != 0 || p[1] != 128 || p[2] != 255 || math.Abs(hauteur-4.0/kmParUnite*grossir) > 1e-9 {
		t.Errorf("%v, blanc à %v", p, hauteur)
	}
}

func TestLImageDebordeDesTerres(t *testing.T) {
	c := cadre{0, 0, 100, 100}
	dedans := remplir(c, [][]point{{{40, 40}, {60, 40}, {60, 60}, {40, 60}}}, 100, 100)
	for _, cas := range []struct {
		x, y int
		oui  bool
	}{{50, 50, true}, {40 - debord + 1, 50, true}, {50, 60 + debord - 2, true}, {40 - debord - 2, 50, false}, {50, 60 + debord + 2, false}, {5, 5, false}} {
		if dedans[cas.y*100+cas.x] != cas.oui {
			t.Errorf("%+v", cas)
		}
	}
}
