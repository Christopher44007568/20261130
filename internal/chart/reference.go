package chart

import "colorgrade/internal/color"

// Grid dimensions of the ColorChecker-style target in the scene.
const (
	Rows = 4
	Cols = 6
)

// Reference is the nominal sRGB (D65) value of each ColorChecker Classic
// patch, row-major. The pipeline compares measured patches against these
// values when rendering the error heatmap.
var Reference = [Rows * Cols]color.RGB{
	// row 0: dark skin, light skin, blue sky, foliage, blue flower, bluish green
	rgb(118, 82, 67), rgb(199, 151, 130), rgb(94, 122, 157), rgb(87, 108, 67), rgb(131, 128, 177), rgb(103, 189, 170),
	// row 1: orange, purplish blue, moderate red, purple, yellow green, orange yellow
	rgb(214, 126, 44), rgb(80, 91, 166), rgb(196, 90, 99), rgb(94, 60, 108), rgb(157, 188, 64), rgb(224, 162, 39),
	// row 2: blue, green, red, yellow, magenta, cyan
	rgb(56, 61, 150), rgb(70, 148, 73), rgb(175, 54, 60), rgb(231, 186, 52), rgb(187, 86, 149), rgb(8, 133, 161),
	// row 3: white, neutral 8, neutral 6.5, neutral 5, neutral 3.5, black
	rgb(243, 243, 242), rgb(200, 200, 200), rgb(160, 160, 160), rgb(122, 122, 121), rgb(85, 85, 85), rgb(52, 52, 52),
}

func rgb(r, g, b uint8) color.RGB { return color.RGB{R: r, G: g, B: b} }

// NeutralTargetL holds the nominal L* values of the bottom-row neutrals.
var NeutralTargetL = [Cols]float64{96.5, 81.3, 66.8, 50.9, 35.7, 20.5}
