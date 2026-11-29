package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	outDir := "../artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	d := buildMap()

	// Zoom 1: national overview — province fills and borders over the
	// national river/lake/road basemap.
	nst := nationalStyle()
	cmin, cmax := bbox(d.Country)
	national := scene{
		style:   nst,
		cam:     fitCamera(cmin, cmax, float64(nst.Width), float64(nst.Height), nst.Margin),
		regions: d.Provinces,
		borders: d.Provinces,
		outer:   d.Country,
		water:   d.Lakes,
		river:   d.River,
		roads:   d.Highways,
	}

	// Zoom 2: focus province — city-level fills and borders, province
	// outline emphasised, same basemap layers cropped by the camera.
	pst := provinceStyle()
	fp := d.Provinces[d.FocusProvince]
	pst.Title = fp.Name + " / PREFECTURES"
	pmin, pmax := bbox(fp.Poly)
	province := scene{
		style:   pst,
		cam:     fitCamera(pmin, pmax, float64(pst.Width), float64(pst.Height), pst.Margin),
		regions: d.Cities,
		borders: d.Cities,
		outer:   fp.Poly,
		water:   d.Lakes,
		river:   d.River,
		roads:   d.Highways,
	}

	// Zoom 3: focus city — street network with casings, city boundary with
	// a strong glow, street-name labels.
	cst := cityStyle()
	fcity := d.Cities[d.FocusCity]
	cst.Title = fcity.Name + " / STREETS"
	ctmin, ctmax := bbox(fcity.Poly)
	city := scene{
		style:   cst,
		cam:     fitCamera(ctmin, ctmax, float64(cst.Width), float64(cst.Height), cst.Margin),
		regions: []Region{fcity},
		borders: nil,
		outer:   fcity.Poly,
		water:   d.Lakes,
		river:   d.River,
		streets: d.Streets,
	}
	for i, line := range d.Streets {
		if i >= len(d.StreetNames) {
			break
		}
		city.stLabels = append(city.stLabels, streetLabel{d.StreetNames[i], line[len(line)/2]})
	}

	outputs := []struct {
		name string
		img  *canvas
	}{
		{"national.png", renderScene(national)},
		{"province-boundaries.png", renderScene(province)},
		{"city-streets.png", renderScene(city)},
	}
	for _, o := range outputs {
		path := filepath.Join(outDir, o.name)
		if err := savePNG(path, o.img.downsample(ss)); err != nil {
			fmt.Fprintln(os.Stderr, "write", path, ":", err)
			os.Exit(1)
		}
		fmt.Println("wrote", path)
	}
}
