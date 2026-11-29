package main

import "math"

// Region is a named administrative unit.
type Region struct {
	Name string
	Poly Polygon
}

// MapData holds every layer the renderer needs, in world coordinates.
type MapData struct {
	Country       Polygon
	Provinces     []Region
	FocusProvince int
	Cities        []Region // cities inside the focus province
	FocusCity     int
	River         Polyline
	Lakes         []Polygon
	Highways      []Polyline // national trunk roads
	Streets       []Polyline // focus-city street network
	StreetNames   []string
}

var provinceNames = []string{
	"BEICHEN", "YUNLAN", "CANGLING", "LINYUAN", "WANGSHU", "QIXIA",
	"SHUOFANG", "BAILU", "QINGWU", "CHIXIA", "LANCANG", "XINGYE",
}

var cityNames = []string{
	"WANGJIANG", "LINCHUAN", "QIXIA", "YUNWU", "CANGYAN", "LANTING", "BAIZE", "QINGYA", "SHOUMEN",
}

var streetNames = []string{
	"CHANGAN ST", "WUTONG AVE", "LINJIANG RD", "WANGYUN ST", "QIXIA LN", "CANGSHAN RD", "LANTING ST", "BAIZE RD",
}

// regularBlob returns an organic closed outline around (cx, cy).
func regularBlob(cx, cy, radius float64, n int, phase float64) Polygon {
	poly := make(Polygon, n)
	for i := 0; i < n; i++ {
		a := 2*math.Pi*float64(i)/float64(n) + phase
		r := radius * (1 + 0.16*math.Sin(3*a+1.7) + 0.09*math.Sin(7*a+0.4) + 0.05*math.Sin(11*a+2.9))
		poly[i] = Point{cx + r*math.Cos(a), cy + r*math.Sin(a)}
	}
	return poly
}

// ringSeeds places k seeds on a jittered ring plus one at the centre.
func ringSeeds(k int, radius, phase float64) []Point {
	seeds := []Point{{0, 0}}
	for i := 0; i < k; i++ {
		a := 2*math.Pi*float64(i)/float64(k) + phase
		r := radius * (1 + 0.22*math.Sin(float64(i)*2.13+phase))
		seeds = append(seeds, Point{r * math.Cos(a), r * math.Sin(a)})
	}
	return seeds
}

func buildMap() *MapData {
	d := &MapData{}

	// Country outline and province partition (Voronoi cells share edges exactly).
	d.Country = regularBlob(0, 0, 560, 72, 0.3)
	pSeeds := ringSeeds(len(provinceNames)-1, 290, 0.15)
	for i, seed := range pSeeds {
		cell := voronoiCell(d.Country, seed, pSeeds)
		if len(cell) >= 3 {
			d.Provinces = append(d.Provinces, Region{provinceNames[i], cell})
		}
	}

	// Focus province: the central cell; partition it into cities.
	d.FocusProvince = 0
	fp := d.Provinces[d.FocusProvince].Poly
	fc := centroid(fp)
	cSeeds := []Point{fc}
	for i := 0; i < len(cityNames)-1; i++ {
		a := 2*math.Pi*float64(i)/float64(len(cityNames)-1) + 0.6
		r := 120 * (1 + 0.3*math.Sin(float64(i)*1.7))
		cSeeds = append(cSeeds, add(fc, Point{r * math.Cos(a), r * math.Sin(a)}))
	}
	for i, seed := range cSeeds {
		cell := voronoiCell(fp, seed, cSeeds)
		if len(cell) >= 3 {
			d.Cities = append(d.Cities, Region{cityNames[i], cell})
		}
	}

	// Focus city: the central city of the focus province.
	d.FocusCity = 0

	// River: a meander crossing the whole country.
	for x := -760.0; x <= 760; x += 24 {
		y := 130*math.Sin(x*0.0042+0.8) + 55*math.Sin(x*0.011+2.1) - 40
		d.River = append(d.River, Point{x, y})
	}

	// Lakes.
	d.Lakes = append(d.Lakes,
		regularBlob(300, -300, 85, 28, 1.1),
		regularBlob(-330, 240, 60, 24, 2.4),
	)

	// Highways: a ring through outer province seats plus a few spokes
	// towards the capital, with jittered endpoints so lines do not all
	// converge on one exact point.
	outer := pSeeds[1:]
	for i := range outer {
		a, b := outer[i], outer[(i+1)%len(outer)]
		mid := mul(add(a, b), 0.5)
		perp := Point{-(b.Y - a.Y), b.X - a.X}
		l := math.Hypot(perp.X, perp.Y)
		mid = add(mid, mul(perp, 26*math.Sin(float64(i)*1.3)/l))
		d.Highways = append(d.Highways, Polyline{a, mid, b})
	}
	for i := 0; i < len(outer); i += 2 {
		s := outer[i]
		end := Point{34 * math.Sin(float64(i)*1.9), 30 * math.Cos(float64(i)*2.3)}
		mid := mul(add(s, end), 0.5)
		mid = add(mid, Point{22 * math.Sin(float64(i)*2.2), 22 * math.Cos(float64(i)*1.4)})
		d.Highways = append(d.Highways, Polyline{s, mid, end})
	}

	// Streets: a jittered grid plus two diagonals, clipped to the focus city.
	city := d.Cities[d.FocusCity].Poly
	cmin, cmax := bbox(city)
	var raw []Polyline
	step := 34.0
	for x := cmin.X - 20; x <= cmax.X+20; x += step {
		raw = append(raw, Polyline{{x, cmin.Y - 30}, {x + 14*math.Sin(x*0.05), cmax.Y + 30}})
	}
	for y := cmin.Y - 20; y <= cmax.Y+20; y += step {
		raw = append(raw, Polyline{{cmin.X - 30, y}, {cmax.X + 30, y + 12*math.Sin(y*0.06)}})
	}
	raw = append(raw,
		Polyline{{cmin.X - 30, cmin.Y - 30}, {cmax.X + 30, cmax.Y + 30}},
		Polyline{{cmin.X - 30, cmax.Y + 30}, {cmax.X + 30, cmin.Y - 30}},
	)
	for _, line := range raw {
		d.Streets = append(d.Streets, clipLineToPolygon(line, city, 6)...)
	}
	d.StreetNames = streetNames

	return d
}
