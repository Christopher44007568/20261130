package main

// Style bundles every zoom-dependent rendering parameter. The three zoom
// levels (national / province / city) each get their own instance so the
// same layers read differently at different scales. Sizes are in final
// output pixels; the renderer supersamples internally.
type Style struct {
	Title    string
	Sub      string
	Width    int
	Height   int
	Margin   float64 // camera fit margin, px
	Bg       rgba
	Water    rgba
	WaterW   float64
	RoadCase rgba
	RoadIn   rgba
	RoadW    float64
	StreetW  float64
	FillA    float64 // alpha of the region-fill layer
	// Boundary treatment: a soft halo (glow) plus a crisp core line, both
	// drawn above water and roads so the basemap never swallows them.
	BorderCore  rgba
	BorderGlow  rgba
	BorderW     float64
	GlowR       float64
	OuterW      float64 // outline of the containing unit (country / province)
	LabelScale  int
	LabelCol    rgba
	LabelHalo   rgba
	ShowRoads   bool
	ShowStreets bool
}

func nationalStyle() Style {
	return Style{
		Title: "NATIONAL OVERVIEW", Sub: "PROVINCE BOUNDARIES ABOVE BASEMAP",
		Width: 1600, Height: 1120, Margin: 110,
		Bg: hex(0xF5F0E4, 1), Water: hex(0x9FC4D8, 1), WaterW: 10,
		RoadCase: hex(0xB09A78, 1), RoadIn: hex(0xEFE6D2, 1), RoadW: 5,
		FillA:      0.55,
		BorderCore: hex(0x37474F, 1), BorderGlow: hex(0xFFFFFF, 0.9),
		BorderW: 2.2, GlowR: 10, OuterW: 4.5,
		LabelScale: 4, LabelCol: hex(0x20343A, 1), LabelHalo: hex(0xF5F0E4, 0.9),
		ShowRoads: true,
	}
}

func provinceStyle() Style {
	return Style{
		Title: "PROVINCE / PREFECTURES", Sub: "CITY BOUNDARIES AND TRUNK ROADS",
		Width: 1400, Height: 1200, Margin: 90,
		Bg: hex(0xF4F1E8, 1), Water: hex(0xA8CADD, 1), WaterW: 12,
		RoadCase: hex(0xAC9573, 1), RoadIn: hex(0xF0E7D3, 1), RoadW: 6,
		FillA:      0.5,
		BorderCore: hex(0x455A64, 1), BorderGlow: hex(0xFFFFFF, 0.85),
		BorderW: 1.8, GlowR: 8, OuterW: 5,
		LabelScale: 4, LabelCol: hex(0x1F3038, 1), LabelHalo: hex(0xF4F1E8, 0.9),
		ShowRoads: true,
	}
}

func cityStyle() Style {
	return Style{
		Title: "CITY / STREET LEVEL", Sub: "STREET NETWORK WITH CITY LIMIT GLOW",
		Width: 1400, Height: 1200, Margin: 80,
		Bg: hex(0xF2EFE6, 1), Water: hex(0xA5C9DC, 1), WaterW: 14,
		RoadCase: hex(0x8F8F8F, 1), RoadIn: hex(0xFFFFFF, 1), RoadW: 4, StreetW: 7,
		FillA:      0.4,
		BorderCore: hex(0x5D4037, 1), BorderGlow: hex(0xFFF8EC, 0.95),
		BorderW: 3, GlowR: 14, OuterW: 3,
		LabelScale: 3, LabelCol: hex(0x3E2F2A, 1), LabelHalo: hex(0xF2EFE6, 0.9),
		ShowRoads: true, ShowStreets: true,
	}
}

// regionPalette returns a deterministic pastel fill for region i.
func regionPalette(i int) rgba {
	palette := []rgba{
		hex(0xE8B4A0, 1), hex(0xA9C6A5, 1), hex(0x9FB8D0, 1), hex(0xD9C58F, 1),
		hex(0xC3A6C9, 1), hex(0xA3CFC2, 1), hex(0xE0A8B6, 1), hex(0xB8C48E, 1),
		hex(0x93B7C9, 1), hex(0xD8B98A, 1), hex(0xB0A9CF, 1), hex(0xA9C9B8, 1),
	}
	return palette[i%len(palette)]
}

func paletteAll() []rgba {
	out := make([]rgba, 12)
	for i := range out {
		out[i] = regionPalette(i)
	}
	return out
}
