package server

import (
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"mri-scroll/internal/mri"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	series := mri.GeneratePhantom(64, 7)
	processed, err := mri.Process(series)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	manifest, err := mri.WriteOutput(processed, dir)
	if err != nil {
		t.Fatal(err)
	}
	return New(processed, manifest, dir).Handler()
}

func TestManifestAndInterpolatedFrameEndpoints(t *testing.T) {
	handler := testHandler(t)

	manifestReq := httptest.NewRequest(http.MethodGet, "/api/manifest", nil)
	manifestRec := httptest.NewRecorder()
	handler.ServeHTTP(manifestRec, manifestReq)
	if manifestRec.Code != http.StatusOK {
		t.Fatalf("manifest status = %d", manifestRec.Code)
	}
	var manifest mri.Manifest
	if err := json.NewDecoder(manifestRec.Body).Decode(&manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.SliceCount != 7 || len(manifest.Slices) != 7 {
		t.Fatalf("manifest 切片数量错误: %+v", manifest)
	}

	z := (manifest.Slices[2].PositionMM + manifest.Slices[3].PositionMM) / 2
	frameReq := httptest.NewRequest(http.MethodGet,
		"/api/frame?kind=corrected&z="+jsonNumber(z), nil)
	frameRec := httptest.NewRecorder()
	handler.ServeHTTP(frameRec, frameReq)
	if frameRec.Code != http.StatusOK {
		t.Fatalf("frame status = %d, body = %s", frameRec.Code, frameRec.Body.String())
	}
	if got := frameRec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := frameRec.Header().Get("X-Interpolated"); got != "1" {
		t.Fatalf("X-Interpolated = %q", got)
	}
	if got := frameRec.Header().Get("X-Slice-Low"); got != "3" {
		t.Fatalf("X-Slice-Low = %q", got)
	}
	if got := frameRec.Header().Get("X-Slice-High"); got != "4" {
		t.Fatalf("X-Slice-High = %q", got)
	}
	if _, err := png.Decode(frameRec.Body); err != nil {
		t.Fatalf("返回内容不是有效 PNG: %v", err)
	}
}

func jsonNumber(v float64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
