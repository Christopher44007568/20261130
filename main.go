package main

import (
	"flag"
	"fmt"
	"os"
)

func usage() {
	fmt.Fprint(os.Stderr, `lidarviz - dependency-free LiDAR point-cloud renderer (Go stdlib only)

Usage:
  lidarviz gen    -out scene.xyzic [-seed 42]
  lidarviz render -in scene.xyzic -out triptych.png [-cam camera.json]
                  [-width 640 -height 480 -point-size 2]
  lidarviz savecam -out camera.json [-width 640 -height 480]

The render command writes the camera it used next to the PNG as
"<out-stem>.camera.json" so every image is fully reproducible.
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "gen":
		err = cmdGen(os.Args[2:])
	case "render":
		err = cmdRender(os.Args[2:])
	case "savecam":
		err = cmdSaveCam(os.Args[2:])
	case "-h", "--help", "help":
		usage()
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "lidarviz: %v\n", err)
		os.Exit(1)
	}
}

func cmdGen(args []string) error {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	out := fs.String("out", "scene.xyzic", "output XYZIC point-cloud file")
	seed := fs.Uint64("seed", 42, "deterministic scene seed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	points := GenerateScene(*seed)
	if err := SavePoints(*out, points); err != nil {
		return err
	}
	fmt.Printf("wrote %d points to %s\n", len(points), *out)
	return nil
}

func cmdRender(args []string) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	in := fs.String("in", "scene.xyzic", "input XYZIC point-cloud file")
	out := fs.String("out", "triptych.png", "output triptych PNG")
	camPath := fs.String("cam", "", "camera JSON (defaults to the built-in scene camera)")
	width := fs.Int("width", 640, "panel width in pixels")
	height := fs.Int("height", 480, "panel height in pixels")
	pointSize := fs.Int("point-size", 2, "rasterized point block radius in pixels")
	if err := fs.Parse(args); err != nil {
		return err
	}
	points, err := LoadPoints(*in)
	if err != nil {
		return err
	}
	cam, err := resolveCamera(*camPath, *width, *height)
	if err != nil {
		return err
	}
	img := BuildTriptych(points, cam, *pointSize)
	if err := SavePNG(*out, img); err != nil {
		return err
	}
	savedCam := cameraSiblingPath(*out)
	if err := SaveCamera(savedCam, cam); err != nil {
		return err
	}
	fmt.Printf("rendered %d points -> %s (camera: %s)\n", len(points), *out, savedCam)
	return nil
}

func cmdSaveCam(args []string) error {
	fs := flag.NewFlagSet("savecam", flag.ContinueOnError)
	out := fs.String("out", "camera.json", "output camera JSON")
	width := fs.Int("width", 640, "camera width in pixels")
	height := fs.Int("height", 480, "camera height in pixels")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cam := SceneCamera(*width, *height)
	if err := SaveCamera(*out, cam); err != nil {
		return err
	}
	fmt.Printf("wrote camera to %s\n", *out)
	return nil
}

func resolveCamera(path string, width, height int) (Camera, error) {
	if path == "" {
		return SceneCamera(width, height), nil
	}
	cam, err := LoadCamera(path)
	if err != nil {
		return Camera{}, err
	}
	cam.Width = width
	cam.Height = height
	return cam, nil
}

func cameraSiblingPath(pngPath string) string {
	base := pngPath
	for i := len(pngPath) - 1; i >= 0; i-- {
		if pngPath[i] == '.' {
			base = pngPath[:i]
			break
		}
		if pngPath[i] == '/' {
			break
		}
	}
	return base + ".camera.json"
}
