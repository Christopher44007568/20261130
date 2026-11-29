package main

import (
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStatsEndpointRespondsToOrientation(t *testing.T) {
	server := NewServer(DefaultScene())
	handler := server.Handler()
	get := func(url string) StatsResponse {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, url, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s returned %d", url, rec.Code)
		}
		var response StatsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response
	}
	a := get("/api/stats?view=single&sensor=0&yaw=3&pitch=58&range=8.8&threshold=0.3")
	b := get("/api/stats?view=single&sensor=0&yaw=180&pitch=58&range=8.8&threshold=0.3")
	if a.CoveredPct <= b.CoveredPct {
		t.Fatalf("yaw should materially change coverage: %.2f vs %.2f", a.CoveredPct, b.CoveredPct)
	}
	if len(a.Sensors) != 1 || a.Sensors[0].Name != "S1" {
		t.Fatalf("unexpected single-sensor payload: %+v", a.Sensors)
	}
}

func TestRenderEndpointReturnsCroppedPNG(t *testing.T) {
	server := NewServer(DefaultScene())
	req := httptest.NewRequest(http.MethodGet,
		"/api/render?view=multi&sensor=1&yaw=250&pitch=62&range=9.2&threshold=0.4", nil)
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("render returned %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("unexpected content type %q", got)
	}
	img, err := png.Decode(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 1068 || img.Bounds().Dy() != 764 {
		t.Fatalf("unexpected crop size %v", img.Bounds())
	}
}
