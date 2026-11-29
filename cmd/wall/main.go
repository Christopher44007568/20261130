// Command wall renders a director's multi-camera monitor wall.
//
// It simulates four cameras with different exposures, aspects, frame
// rates and clock offsets, synchronizes them to one reference time,
// tone-normalizes every feed (without hiding clipped highlights), and
// writes a 2x2 quad wall plus a full-screen single-camera view.
//
// Pure standard library; output is PNG.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"

	wall "monitorwall"
)

func main() {
	t := flag.Float64("t", 2.0, "reference time in seconds (all views sync to it)")
	cam := flag.Int("cam", 0, "camera index for the single-iso view (0-3)")
	outDir := flag.String("out", "artifacts", "output directory")
	zebra := flag.Bool("zebra", true, "stripe overlay on clipped (blown) pixels")
	flag.Parse()

	cams := wall.DefaultCrew()
	if *cam < 0 || *cam >= len(cams) {
		log.Fatalf("cam must be in [0,%d]", len(cams)-1)
	}

	// Synchronized capture: every camera picks the frame on air at t.
	frames := make([]*wall.Frame, len(cams))
	fmt.Printf("reference time t=%.3fs\n", *t)
	for i, c := range cams {
		frames[i] = c.CaptureAt(*t)
		fmt.Printf("  %-6s frame #%4d captured at %.4fs (offset %+.3fs, %.2f fps)\n",
			c.Name, c.SyncIndex(*t), frames[i].Time, c.Offset, c.FPS)
	}

	// Tone normalization toward CAM-A's mid-tones; clipped stays clipped.
	norm := wall.NewNormalizer(cams, frames)
	normFrames := make([]*wall.Frame, len(cams))
	for i, f := range frames {
		normFrames[i] = norm.Apply(f)
		fmt.Printf("  %-6s exposure gain x%.2f -> normalized x%.2f\n",
			cams[i].Name, cams[i].Gain, cams[i].Gain*norm.Gain(cams[i]))
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	quad := wall.QuadWall(cams, norm, normFrames, 640, 360, *zebra)
	writePNG(filepath.Join(*outDir, "quad_wall.png"), quad)

	iso := wall.SingleView(normFrames[*cam], norm, 1280, 720, *zebra)
	writePNG(filepath.Join(*outDir, "single_view.png"), iso)

	fmt.Printf("wrote %s and %s\n",
		filepath.Join(*outDir, "quad_wall.png"),
		filepath.Join(*outDir, "single_view.png"))
}

func writePNG(path string, img image.Image) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
