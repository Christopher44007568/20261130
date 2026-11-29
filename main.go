package main

import (
	_ "embed"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
)

//go:embed sample.xyz
var sampleXYZ string

func main() {
	in := flag.String("in", "", "molecule file (extended XYZ); empty uses the built-in sample")
	out := flag.String("out", "render", "output PNG path prefix")
	width := flag.Int("w", 640, "image width")
	height := flag.Int("h", 480, "image height")
	site := flag.Int("site", -1, "active-site atom index (1-based), overrides SITE record")
	flag.Parse()

	var src string
	if *in == "" {
		src = sampleXYZ
	} else {
		b, err := os.ReadFile(*in)
		if err != nil {
			fatal(err)
		}
		src = string(b)
	}
	mol, err := ParseMolecule(strings.NewReader(src))
	if err != nil {
		fatal(err)
	}
	if *site > 0 {
		mol.Site = *site - 1
	}
	fmt.Printf("atoms=%d bonds=%d site=%d\n", len(mol.Atoms), len(mol.Bonds), mol.Site+1)

	center := mol.Center()
	radius := mol.Radius(center)
	const fov = 35.0

	// 1. Default view: whole molecule from a three-quarter direction.
	defDir := V(0.45, 0.35, 1).Norm()
	renderView(mol, center, radius, fov, defDir, 0, *out+"_default.png", *width, *height)

	// 2. Rotated view: orbit the camera 60 deg around Y, then 20 deg around X.
	rotDir := rotX(rotY(defDir, 60*math.Pi/180), 20*math.Pi/180)
	renderView(mol, center, radius, fov, rotDir, 0, *out+"_rotated.png", *width, *height)

	// 3. Active-site close-up: camera on the site atom, surroundings faded
	//    to transparent so depth-sorted blending is exercised.
	if mol.Site >= 0 && mol.Site < len(mol.Atoms) {
		sitePos := mol.Atoms[mol.Site].Pos
		siteDir := V(0.3, 0.55, 1).Norm()
		renderView(mol, sitePos, 3.4, fov, siteDir, 3.6, *out+"_site.png", *width, *height)
	}
}

// renderView builds the scene, renders, applies occlusion hints and saves.
// fadeDist > 0 makes atoms farther than that from target transparent.
func renderView(mol *Molecule, target Vec3, radius, fov float64, dir Vec3, fadeDist float64, path string, w, h int) {
	dist := radius/math.Tan(fov*math.Pi/360)*1.12 + 1.0
	cam := Camera{
		Eye:    target.Add(dir.Scale(dist)),
		Target: target,
		Up:     V(0, 1, 0),
		FovY:   fov,
	}
	scene := BuildScene(mol, target, fadeDist)
	fogNear := dist - radius*0.9
	fogFar := dist + radius*2.2
	img, depth := Render(scene, cam, w, h, fogNear, fogFar)
	ApplyOcclusionHints(img, depth, fogFar)
	f, err := os.Create(path)
	if err != nil {
		fatal(err)
	}
	defer f.Close()
	if err := WritePNG(f, img); err != nil {
		fatal(err)
	}
	fmt.Println("wrote", path)
}

func rotY(v Vec3, a float64) Vec3 {
	c, s := math.Cos(a), math.Sin(a)
	return V(v.X*c+v.Z*s, v.Y, -v.X*s+v.Z*c)
}

func rotX(v Vec3, a float64) Vec3 {
	c, s := math.Cos(a), math.Sin(a)
	return V(v.X, v.Y*c-v.Z*s, v.Y*s+v.Z*c)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
