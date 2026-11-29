package main

import (
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDirectionUVRoundTrip(t *testing.T) {
	for y := 1; y < 20; y++ {
		for x := 0; x < 20; x++ {
			u := (float64(x) + 0.5) / 20
			v := (float64(y) + 0.5) / 20
			d := dirFromUV(u, v)
			gotU, gotV := uvFromDir(d)
			again := dirFromUV(gotU, gotV)
			err := length(sub(d, again))
			if err > 1e-9 {
				t.Fatalf("direction round trip error %.3g at u=%.3f v=%.3f", err, u, v)
			}
		}
	}
}

func TestSphericalUnwrapKeepsLinearSignal(t *testing.T) {
	source := newEnvMap(96, 48)
	target := rgb{0.42, 0.17, 0.08}
	for i := range source.pixels {
		source.pixels[i] = target
	}
	sphere := renderSphereCapture(source, 128)
	unwrapped := unwrapSphere(sphere, source, 96, 48)
	for i, c := range unwrapped.pixels {
		if math.Abs(c.r-target.r) > 1e-8 || math.Abs(c.g-target.g) > 1e-8 || math.Abs(c.b-target.b) > 1e-8 {
			t.Fatalf("unexpected unwrap sample %d: %+v", i, c)
		}
	}
}

func TestToneMapKeepsHighlightChromatic(t *testing.T) {
	hot := toneMap(rgb{24, 12, 4}, 1)
	peak := math.Max(hot.r, math.Max(hot.g, hot.b))
	if peak >= 0.995 {
		t.Fatalf("highlight reached display white: %+v", hot)
	}
	if peak-luma(hot) < 0.08 {
		t.Fatalf("highlight lost chroma: %+v", hot)
	}
}

func TestApplicationPipeline(t *testing.T) {
	app, err := buildApplication()
	if err != nil {
		t.Fatal(err)
	}
	aligned := app.grayValue * app.alignScale
	if math.Abs(aligned-0.18) > 1e-9 {
		t.Fatalf("aligned gray card = %.9f", aligned)
	}
	if app.info.Stats.PureWhite != 0 {
		t.Fatalf("found %d display-white highlight pixels", app.info.Stats.PureWhite)
	}
	if len(app.layers) != len(roughnessLevels) {
		t.Fatalf("roughness layers = %d", len(app.layers))
	}
	if peakLuminance(app.layers[len(app.layers)-1]) >= peakLuminance(app.layers[0]) {
		t.Fatal("roughness filter did not broaden the highlight peak")
	}
	if app.info.Stats.Peak <= 1 {
		t.Fatalf("expected HDR highlights above display white, peak %.2f", app.info.Stats.Peak)
	}
}

func TestHTTPEndpoints(t *testing.T) {
	app, err := buildApplication()
	if err != nil {
		t.Fatal(err)
	}
	handler := app.handler()
	requests := []struct {
		path        string
		contentType string
	}{
		{"/", "text/html; charset=utf-8"},
		{"/api/scene", "application/json; charset=utf-8"},
		{"/api/environment.f32", "application/octet-stream"},
		{"/api/environment.png?level=3", "image/png"},
		{"/api/sphere.png", "image/png"},
	}
	for _, test := range requests {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s returned %d", test.path, recorder.Code)
		}
		if got := recorder.Header().Get("Content-Type"); got != test.contentType {
			t.Fatalf("%s content type %q, want %q", test.path, got, test.contentType)
		}
		if recorder.Body.Len() == 0 {
			t.Fatalf("%s returned an empty body", test.path)
		}
	}
}
