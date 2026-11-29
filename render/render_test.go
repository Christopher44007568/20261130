package render

import (
	"bytes"
	"image"
	"strings"
	"testing"

	"siteanim/engine"
	"siteanim/schedule"
)

const renderCSV = `id,type,floor,batch,phase,sequence,x,y,z,dx,dy,dz
FT-0,FOOTING,F0,B0,FOUNDATION,1,0,0,0,1,1,1
FT-1,FOOTING,F0,B0,FOUNDATION,2,4,0,0,1,1,1
CB-0,COLUMN,F1,B1,SUBSTRUCTURE,3,0,0,1,1,1,4
BM-0,BEAM,F1,B2,SUPERSTRUCTURE,4,0,0,4.5,4,1,0.5
RF-0,SLAB,F2,B3,TOPPING,5,0,0,8.5,4,4,0.3
`

func newTestEngine(t *testing.T, f schedule.Filters) (*schedule.Schedule, *engine.Engine) {
	t.Helper()
	s, err := schedule.ReadAndValidate(strings.NewReader(renderCSV), schedule.ParseCSV)
	if err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(s, f)
	if err != nil {
		t.Fatal(err)
	}
	return s, e
}

// countColors counts pixels that are "close" to target within a tolerance.
func countColors(img *image.RGBA, target RGBA, tol int) int {
	n := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if abs(int(img.Pix[i])-int(target.R)) <= tol &&
			abs(int(img.Pix[i+1])-int(target.G)) <= tol &&
			abs(int(img.Pix[i+2])-int(target.B)) <= tol {
			n++
		}
	}
	return n
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestEmptySiteHasNoShadowsOrComponents(t *testing.T) {
	s, e := newTestEngine(t, schedule.Filters{})
	r := NewRenderer(s, 320, 240, 20)
	f, _ := e.JumpTo(0)
	c := r.Frame(f, 320, 240, "EMPTY")

	for _, p := range schedule.Phases() {
		if countColors(c.Img, r.Pal.Phase[p], 0) != 0 {
			t.Fatalf("empty frame must contain no %s component pixels", p)
		}
	}
	// Nothing may darken the background on the empty site.
	for y := 27; y < c.Height(); y++ {
		for x := 0; x < c.Width(); x++ {
			i := c.Img.PixOffset(x, y)
			want := r.Pal.Background
			// Grid lines are allowed; everything else is not.
			isGrid := c.Img.Pix[i] == r.Pal.Grid.R &&
				c.Img.Pix[i+1] == r.Pal.Grid.G &&
				c.Img.Pix[i+2] == r.Pal.Grid.B
			isBG := c.Img.Pix[i] == want.R &&
				c.Img.Pix[i+1] == want.G &&
				c.Img.Pix[i+2] == want.B
			if !isGrid && !isBG {
				t.Fatalf("empty frame contains unexpected pixel at (%d,%d)", x, y)
			}
		}
	}
}

func TestInstalledComponentCastsShadow(t *testing.T) {
	s, e := newTestEngine(t, schedule.Filters{})
	r := NewRenderer(s, 320, 240, 20)
	empty, _ := e.JumpTo(0)
	before := r.Frame(empty, 320, 240, "EMPTY")

	f, _ := e.JumpTo(1)
	c := r.Frame(f, 320, 240, "STEP 1")

	// The shadow is a translucent dark quad over the opaque background, so
	// it appears as pixels darkened relative to the empty site. Header and
	// solid component pixels are excluded.
	shadowPixels := 0
	for y := 27; y < c.Height(); y++ {
		for x := 0; x < c.Width(); x++ {
			i := c.Img.PixOffset(x, y)
			isComponent := false
			for _, face := range r.Pal.FaceShade {
				if countColorsAt(c.Img, x, y, shade(r.Pal.Phase[schedule.PhaseFoundation], face), 2) {
					isComponent = true
				}
			}
			if isComponent {
				continue
			}
			dr := int(c.Img.Pix[i]) - int(before.Img.Pix[i])
			dg := int(c.Img.Pix[i+1]) - int(before.Img.Pix[i+1])
			db := int(c.Img.Pix[i+2]) - int(before.Img.Pix[i+2])
			if dr < -4 && dg < -4 && db < -4 {
				shadowPixels++
			}
		}
	}
	if shadowPixels == 0 {
		t.Fatal("installed footing should produce translucent shadow pixels")
	}
	if countColors(c.Img, r.Pal.Phase[schedule.PhaseFoundation], 2) == 0 {
		t.Fatal("foundation component pixels missing")
	}
}

func countColorsAt(img *image.RGBA, x, y int, target RGBA, tol int) bool {
	i := img.PixOffset(x, y)
	return abs(int(img.Pix[i])-int(target.R)) <= tol &&
		abs(int(img.Pix[i+1])-int(target.G)) <= tol &&
		abs(int(img.Pix[i+2])-int(target.B)) <= tol
}

func TestRenderedGeometryGrowsAsInstallationAdvances(t *testing.T) {
	s, e := newTestEngine(t, schedule.Filters{})
	r := NewRenderer(s, 320, 240, 20)

	early, _ := e.JumpTo(1)
	c1 := r.Frame(early, 320, 240, "STEP 1")
	n1 := countAllComponentPixels(r, c1)

	late, _ := e.JumpTo(e.TotalSteps())
	c2 := r.Frame(late, 320, 240, "FINAL")
	n2 := countAllComponentPixels(r, c2)
	if n2 <= n1 {
		t.Fatalf("component pixel area did not grow: %d -> %d", n1, n2)
	}
}

// countAllComponentPixels counts pixels matching any shaded phase color.
func countAllComponentPixels(r *Renderer, c *Canvas) int {
	total := 0
	for _, p := range schedule.Phases() {
		for _, factor := range r.Pal.FaceShade {
			total += countColors(c.Img, shade(r.Pal.Phase[p], factor), 2)
		}
	}
	return total
}

func TestFilteredFrameHidesUnselectedPhases(t *testing.T) {
	s, e := newTestEngine(t, schedule.Filters{Types: []string{"FOOTING"}})
	r := NewRenderer(s, 320, 240, 20)
	f, _ := e.JumpTo(e.TotalSteps())
	c := r.Frame(f, 320, 240, "FILTERED")
	if countColors(c.Img, r.Pal.Phase[schedule.PhaseTopping], 2) != 0 {
		t.Fatal("topping slab must not render under a footing-only filter")
	}
}

func TestContactSheetContainsFourLegends(t *testing.T) {
	s, e := newTestEngine(t, schedule.Filters{})
	r := NewRenderer(s, 200, 160, 12)
	frames := e.PhaseEndFrames()
	cfg := SheetConfig{
		ThumbW: 200, ThumbH: 160, Gap: 8, LegendH: 56,
		LabelScale: 1, ThumbMargin: 12, TagH: 16,
	}
	sheet := ContactSheet(r, frames, s, cfg)
	w, h := cfg.SheetSize()
	if sheet.Width() != w || sheet.Height() != h {
		t.Fatalf("sheet size = %dx%d, want %dx%d", sheet.Width(), sheet.Height(), w, h)
	}
	for _, p := range schedule.Phases() {
		if countColors(sheet.Img, r.Pal.Phase[p], 0) == 0 {
			t.Fatalf("legend missing phase block %s", p)
		}
	}
}

func TestEncodersProduceOutput(t *testing.T) {
	s, e := newTestEngine(t, schedule.Filters{})
	r := NewRenderer(s, 200, 160, 12)
	var pngBuf, gifBuf bytes.Buffer

	f, _ := e.JumpTo(2)
	if err := WritePNG(&pngBuf, r.Frame(f, 200, 160, "PNG")); err != nil {
		t.Fatal(err)
	}
	if pngBuf.Len() == 0 || pngBuf.Bytes()[0] != 0x89 {
		t.Fatal("PNG output invalid")
	}

	all := e.ReplayAll()
	frames := make([]*Canvas, len(all))
	for i, fr := range all {
		frames[i] = r.Frame(fr, 200, 160, "GIF")
	}
	if err := WriteGIF(&gifBuf, frames, 5); err != nil {
		t.Fatal(err)
	}
	if gifBuf.Len() == 0 || string(gifBuf.Bytes()[:3]) != "GIF" {
		t.Fatal("GIF output invalid")
	}
}

func TestFitCameraProjectsInsideCanvas(t *testing.T) {
	s, _ := newTestEngine(t, schedule.Filters{})
	minX, minY, minZ, maxX, maxY, maxZ := WorldBounds(s)
	cam := FitCamera(minX, minY, minZ, maxX, maxY, maxZ, 320, 240, 20)
	for _, c := range s.Components {
		for _, p := range []Point{
			cam.Project(c.X, c.Y, c.Z),
			cam.Project(c.X+c.DX, c.Y+c.DY, c.Z+c.DZ),
		} {
			if p.X < 20 || p.X > 300 || p.Y < 20 || p.Y > 220 {
				t.Fatalf("projection %v outside canvas margins", p)
			}
		}
	}
}
