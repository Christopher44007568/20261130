package main

import (
	"bytes"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

var (
	testVolumeOnce sync.Once
	testVolume     *Volume
)

func getTestVolume() *Volume {
	testVolumeOnce.Do(func() {
		testVolume = NewVolume(20261130)
	})
	return testVolume
}

func TestVolumeProjectionBounds(t *testing.T) {
	volume := getTestVolume()
	var fiberPeak, nucleiPeak float64
	for i := range volume.MIPFiber {
		fiberPeak = math.Max(fiberPeak, float64(volume.MIPFiber[i]))
		nucleiPeak = math.Max(nucleiPeak, float64(volume.MIPNuclei[i]))
		depth := float64(volume.DepthMap[i])
		if volume.Strength[i] > 0 && (depth < 0 || depth > 1) {
			t.Fatalf("depth outside [0,1] at %d: %f", i, depth)
		}
	}
	if fiberPeak < 200 || nucleiPeak < 150 {
		t.Fatalf("projection peaks too low: fiber=%f nuclei=%f", fiberPeak, nucleiPeak)
	}
	if len(volume.Hotspots) < 3 || len(volume.Hotspots) > 5 {
		t.Fatalf("expected 3-5 hotspots, got %d", len(volume.Hotspots))
	}
	for _, hotspot := range volume.Hotspots {
		if hotspot.X <= 0 || hotspot.X >= 1 || hotspot.Y <= 0 || hotspot.Y >= 1 {
			t.Fatalf("hotspot outside normalized bounds: %+v", hotspot)
		}
	}
}

func TestViewportKeepsSquarePhysicalCrop(t *testing.T) {
	volume := getTestVolume()
	view := viewport{Mode: modeMIP, Size: 200, Zoom: 3.2, CenterX: 0.43, CenterY: 0.61}
	x0, y0, ok := volume.projectPoint(0, 0, view)
	if !ok {
		t.Fatal("top-left corner should be inside the crop")
	}
	x1, y1, ok := volume.projectPoint(view.Size-1, view.Size-1, view)
	if !ok {
		t.Fatal("bottom-right corner should be inside the crop")
	}
	if math.Abs((x1-x0)-(y1-y0)) > 1.01 {
		t.Fatalf("crop is not isotropic: dx=%f dy=%f", x1-x0, y1-y0)
	}
	if math.Abs((x1-x0)-float64(volume.Width)/view.Zoom) > 2 {
		t.Fatalf("crop width does not match zoom: %f", x1-x0)
	}
}

func TestRenderModesAreDistinct(t *testing.T) {
	volume := getTestVolume()
	view := viewport{Mode: modeMIP, Size: 168, Zoom: 2.4, CenterX: 0.53, CenterY: 0.47}
	hashes := map[string]uint64{}
	for _, mode := range []renderMode{modeMIP, modeDepth, modeVolume} {
		view.Mode = mode
		img := volume.render(view)
		if img.Bounds().Dx() != view.Size || img.Bounds().Dy() != view.Size {
			t.Fatalf("%s render is not square: %v", mode, img.Bounds())
		}
		var hash uint64 = 1469598103934665603
		bright := 0
		for i := 0; i < len(img.Pix); i += 4 {
			hash ^= uint64(img.Pix[i])
			hash *= 1099511628211
			hash ^= uint64(img.Pix[i+1])
			hash *= 1099511628211
			if img.Pix[i] > 242 && img.Pix[i+1] > 242 && img.Pix[i+2] > 242 {
				bright++
			}
		}
		hashes[string(mode)] = hash
		if fraction := float64(bright) / float64(view.Size*view.Size); fraction > 0.06 {
			t.Fatalf("%s highlights cover %.1f%% of the slice", mode, fraction*100)
		}
	}
	if hashes["mip"] == hashes["depth"] || hashes["depth"] == hashes["volume"] {
		t.Fatal("projection modes should produce distinct images")
	}
}

func TestRenderEndpointAndValidation(t *testing.T) {
	app := &server{volume: getTestVolume(), cache: newRenderCache(4)}
	request := httptest.NewRequest(http.MethodGet, "/api/render?mode=mip&size=240&zoom=2&cx=.4&cy=.6", nil)
	recorder := httptest.NewRecorder()
	app.handleRender(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("render status = %d", recorder.Code)
	}
	if contentType := recorder.Header().Get("Content-Type"); contentType != "image/png" {
		t.Fatalf("content type = %q", contentType)
	}
	img, err := png.Decode(bytes.NewReader(recorder.Body.Bytes()))
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	if img.Bounds().Dx() != 240 || img.Bounds().Dy() != 240 {
		t.Fatalf("unexpected image bounds: %v", img.Bounds())
	}

	badRequest := httptest.NewRequest(http.MethodGet, "/api/render?mode=nope", nil)
	badRecorder := httptest.NewRecorder()
	app.handleRender(badRecorder, badRequest)
	if badRecorder.Code != http.StatusBadRequest {
		t.Fatalf("invalid mode status = %d", badRecorder.Code)
	}

	nanRequest := httptest.NewRequest(http.MethodGet, "/api/render?mode=mip&zoom=NaN", nil)
	nanRecorder := httptest.NewRecorder()
	app.handleRender(nanRecorder, nanRequest)
	if nanRecorder.Code != http.StatusBadRequest {
		t.Fatalf("non-finite zoom status = %d", nanRecorder.Code)
	}
}
