package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"net/http"
	"slices"
	"sync"
	"time"
)

const (
	// Altitudes : RGE ALTI de l'IGN, par la Géoplateforme. Licence Ouverte.
	adresseAltitudes = "https://data.geopf.fr/wms-r/wms?SERVICE=WMS&VERSION=1.3.0&REQUEST=GetMap&LAYERS=ELEVATION.ELEVATIONGRIDCOVERAGE.HIGHRES&STYLES=&CRS=CRS:84&FORMAT=image/x-bil;bits=32"
	// Image : mosaïque Sentinel-2 de 2016, par EOX. CC-BY 4.0 ; celles d'après 2018 interdisent l'usage commercial.
	adresseSatellite = "https://tiles.maps.eox.at/wms?SERVICE=WMS&VERSION=1.1.1&REQUEST=GetMap&LAYERS=s2cloudless&STYLES=&SRS=EPSG:4326&FORMAT=image/jpeg"

	// grossir multiplie la hauteur des montagnes : à l'échelle, le mont Blanc ferait 0,6 unité.
	grossir = 7
	// largeurAltitudes est aussi le nombre de sommets du terrain dans la page, d'ouest en est.
	largeurAltitudes, largeurImage = 512, 3072
	// finesse est le nombre de mesures lues par pixel d'altitude, dans chaque sens.
	finesse = 4
	// Le terrain est plat jusqu'à plat unités du centre d'une ville, son socle, puis rejoint le reste à pente unités : moins que
	// l'écart entre deux villes, pour ne pas pencher la voisine.
	plat, pente = 3, 4.5
	// debord est ce que l'on garde de l'image autour des terres, en pixels : la côte ne prend pas la couleur du vide.
	debord = 12
)

// cadre est le rectangle que couvrent les deux images, en unités de la map.
type cadre struct{ ouest, nord, est, sud float64 }

// relief est le décor de la map : ses deux images, et ce que la map en dit.
type relief struct {
	cadre
	altitudes, image []byte
	hauteur          float64
}

// terrain est une grille d'altitudes en mètres, ligne par ligne depuis le nord.
type terrain struct {
	cadre
	large, haut int
	metres      []float64
}

// lireRelief prépare le décor des terres de contours, aplani sous les villes.
func lireRelief(contours [][]point, villes []ville) (relief, error) {
	r := relief{cadre: entourer(contours)}
	var t terrain
	var fautes [2]error
	var attente sync.WaitGroup
	attente.Go(func() { t, fautes[0] = lireTerrain(r.cadre) })
	attente.Go(func() { r.image, fautes[1] = lireImage(r.cadre, contours) })
	attente.Wait()
	if err := errors.Join(fautes[:]...); err != nil {
		return relief{}, err
	}
	for _, v := range villes {
		t.aplanir(v.x, v.z)
	}
	var err error
	r.altitudes, r.hauteur, err = t.dessiner()
	return r, err
}

// entourer donne le rectangle des terres, avec une marge.
func entourer(contours [][]point) cadre {
	c := cadre{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, tour := range contours {
		for _, p := range tour {
			c.ouest, c.nord, c.est, c.sud = min(c.ouest, p[0]), min(c.nord, p[1]), max(c.est, p[0]), max(c.sud, p[1])
		}
	}
	return cadre{math.Floor(c.ouest) - 1, math.Floor(c.nord) - 1, math.Ceil(c.est) + 1, math.Ceil(c.sud) + 1}
}

func (c cadre) hauteurPour(large int) int {
	return int(math.Round(float64(large) * (c.sud - c.nord) / (c.est - c.ouest)))
}

// demander lit une image de ce cadre. La projection de la map est droite : les degrés se répartissent comme les unités.
func (c cadre) demander(adresse string, large, haut int) ([]byte, error) {
	ouest, nord := deprojeter(c.ouest, c.nord)
	est, sud := deprojeter(c.est, c.sud)
	client := http.Client{Timeout: 2 * time.Minute}
	reponse, err := client.Get(fmt.Sprintf("%s&BBOX=%f,%f,%f,%f&WIDTH=%d&HEIGHT=%d", adresse, ouest, sud, est, nord, large, haut))
	if err != nil {
		return nil, err
	}
	defer reponse.Body.Close()
	if reponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s : %s", adresse, reponse.Status)
	}
	return io.ReadAll(reponse.Body)
}

func lireTerrain(c cadre) (terrain, error) {
	t := terrain{cadre: c, large: largeurAltitudes, haut: c.hauteurPour(largeurAltitudes)}
	large, haut := t.large*finesse, t.haut*finesse
	brut, err := c.demander(adresseAltitudes, large, haut)
	if err != nil {
		return t, err
	}
	if len(brut) != 4*large*haut {
		return t, fmt.Errorf("altitudes : %d octets au lieu de %d", len(brut), 4*large*haut)
	}
	t.metres = resumer(brut, t.large, t.haut)
	return t, nil
}

// resumer fait la moyenne des mesures de chaque pixel. Là où rien n'est mesuré, à l'étranger et en mer, le terrain prolonge le
// point connu le plus proche : sinon, il plongerait juste avant la frontière.
func resumer(brut []byte, large, haut int) []float64 {
	metres := make([]float64, large*haut)
	var connus []int
	for i := range metres {
		total, n := 0.0, 0
		for dy := range finesse {
			for dx := range finesse {
				k := (i/large*finesse+dy)*large*finesse + i%large*finesse + dx
				m := float64(math.Float32frombits(binary.LittleEndian.Uint32(brut[4*k:])))
				if m > -100 && m < 5000 { // le reste veut dire : pas de mesure
					total, n = total+m, n+1
				}
			}
		}
		metres[i] = math.NaN()
		if n > 0 {
			metres[i] = max(0, total/float64(n))
			connus = append(connus, i)
		}
	}
	for len(connus) > 0 { // chaque tour avance d'un pixel
		i := connus[0]
		connus = connus[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, y := i%large+d[0], i/large+d[1]
			if x >= 0 && x < large && y >= 0 && y < haut && math.IsNaN(metres[y*large+x]) {
				metres[y*large+x] = metres[i]
				connus = append(connus, y*large+x)
			}
		}
	}
	return metres
}

// aplanir donne au sol d'une ville son altitude moyenne.
func (t terrain) aplanir(x, z float64) {
	autour := func(faire func(i int, loin float64)) {
		for i := range t.metres {
			px := t.ouest + (t.est-t.ouest)*float64(i%t.large)/float64(t.large-1)
			pz := t.nord + (t.sud-t.nord)*float64(i/t.large)/float64(t.haut-1)
			if loin := math.Hypot(px-x, pz-z); loin < pente {
				faire(i, loin)
			}
		}
	}
	total, n := 0.0, 0
	autour(func(i int, loin float64) {
		if loin <= plat {
			total, n = total+t.metres[i], n+1
		}
	})
	if n == 0 {
		return
	}
	autour(func(i int, loin float64) {
		part := max(0, (loin-plat)/(pente-plat))
		part = part * part * (3 - 2*part)
		t.metres[i] = t.metres[i]*part + total/float64(n)*(1-part)
	})
}

// dessiner écrit les altitudes en gris, et donne la hauteur du blanc en unités. Le gris est la racine de l'altitude : avec 256
// gris, les collines gardent leurs nuances, et les sommets n'en ont pas besoin.
func (t terrain) dessiner() ([]byte, float64, error) {
	haut := 1.0
	for _, m := range t.metres {
		haut = max(haut, m)
	}
	gris := image.NewGray(image.Rect(0, 0, t.large, t.haut))
	for i, m := range t.metres {
		gris.Pix[i] = uint8(math.Round(255 * math.Sqrt(m/haut)))
	}
	var fichier bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&fichier, gris)
	return fichier.Bytes(), haut / 1000 / kmParUnite * grossir, err
}

// voile adoucit l'image satellite, et remplit ce qui est loin des terres.
var voile = color.RGBA{230, 234, 210, 255}

func lireImage(c cadre, contours [][]point) ([]byte, error) {
	large, haut := largeurImage, c.hauteurPour(largeurImage)
	brut, err := c.demander(adresseSatellite, large, haut)
	if err != nil {
		return nil, err
	}
	source, err := jpeg.Decode(bytes.NewReader(brut))
	if err != nil {
		return nil, fmt.Errorf("image satellite : %w", err)
	}
	dedans := remplir(c, contours, large, haut)
	sortie := image.NewRGBA(image.Rect(0, 0, large, haut))
	for y := range haut {
		for x := range large {
			couleur := voile
			if dedans[y*large+x] {
				r, v, b, _ := source.At(x, y).RGBA()
				couleur = color.RGBA{eclaircir(r, voile.R), eclaircir(v, voile.G), eclaircir(b, voile.B), 255}
			}
			sortie.SetRGBA(x, y, couleur)
		}
	}
	var fichier bytes.Buffer
	err = jpeg.Encode(&fichier, sortie, &jpeg.Options{Quality: 80})
	return fichier.Bytes(), err
}

// eclaircir rend lisibles des noms écrits sur l'image : plus de lumière, moins de contraste, puis un quart de voile.
func eclaircir(v uint32, vers uint8) uint8 {
	clair := min(1, float64(v)/0xffff*1.75)
	clair = (clair-0.5)*0.9 + 0.5
	return uint8(math.Round(255*clair*0.75 + float64(vers)*0.25))
}

// remplir dit quels pixels sont sur une terre, ou à moins de debord d'elle.
func remplir(c cadre, contours [][]point, large, haut int) []bool {
	dedans := make([]bool, large*haut)
	for _, tour := range contours {
		for y := range haut {
			z := c.nord + (c.sud-c.nord)*(float64(y)+0.5)/float64(haut)
			for _, t := range traverses(tour, z) {
				de := int((t[0]-c.ouest)/(c.est-c.ouest)*float64(large)) - debord
				a := int((t[1]-c.ouest)/(c.est-c.ouest)*float64(large)) + debord
				for dy := -debord; dy <= debord; dy++ {
					if y+dy < 0 || y+dy >= haut {
						continue
					}
					for x := max(0, de); x <= min(large-1, a); x++ {
						dedans[(y+dy)*large+x] = true
					}
				}
			}
		}
	}
	return dedans
}

// traverses donne les morceaux d'une ligne d'ouest en est qui sont à l'intérieur d'un contour.
func traverses(tour []point, z float64) (morceaux [][2]float64) {
	var bords []float64
	for i, a := range tour {
		b := tour[(i+1)%len(tour)]
		if (a[1] > z) != (b[1] > z) {
			bords = append(bords, a[0]+(z-a[1])/(b[1]-a[1])*(b[0]-a[0]))
		}
	}
	slices.Sort(bords)
	for i := 0; i+1 < len(bords); i += 2 {
		morceaux = append(morceaux, [2]float64{bords[i], bords[i+1]})
	}
	return morceaux
}
