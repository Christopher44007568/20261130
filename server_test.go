package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestConfigExposesLensProfilesAndPresets(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/config", nil)
	response := httptest.NewRecorder()
	newMonitorServer().routes().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, want := range []string{`"prime32"`, `"prime85"`, `"2.39:1"`, `"focusM":3`} {
		if !strings.Contains(body, want) {
			t.Errorf("config missing %s: %s", want, body)
		}
	}
}

func TestLensSwitchReportsNewFocalLength(t *testing.T) {
	server := newMonitorServer().routes()
	for lens, focal := range map[string]string{"prime32": "32", "prime85": "85"} {
		request := httptest.NewRequest(http.MethodGet,
			"/api/frame?lens="+lens+"&aspect=2.39&focus=0.35&w=480&h=270", nil)
		response := httptest.NewRecorder()
		server.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("%s status = %d, body = %s", lens, response.Code, response.Body.String())
		}
		if got := response.Header().Get("X-Monitor-Focal-Mm"); got != focal {
			t.Errorf("%s focal header = %q, want %q", lens, got, focal)
		}
		img, err := png.Decode(bytes.NewReader(response.Body.Bytes()))
		if err != nil {
			t.Fatalf("decode %s png: %v", lens, err)
		}
		if img.Bounds().Dx() != 480 || img.Bounds().Dy() != 270 {
			t.Errorf("unexpected dimensions %v", img.Bounds())
		}
	}
}

func TestExportSetsDownloadName(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet,
		"/api/export?lens=prime50&aspect=16:9&focus=3", nil)
	response := httptest.NewRecorder()
	newMonitorServer().routes().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d", response.Code)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "image/png" {
		t.Errorf("content type = %q", contentType)
	}
	disposition := response.Header().Get("Content-Disposition")
	if !strings.Contains(disposition, "attachment") || !strings.Contains(disposition, "monitor_prime50_16-9_3.00m.png") {
		t.Errorf("content disposition = %q", disposition)
	}
}

func TestFrameRejectsUnknownLens(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/frame?lens=no_such_lens", nil)
	response := httptest.NewRecorder()
	newMonitorServer().routes().ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", response.Code)
	}
}

func TestSourceUploadReplacesAndResetsPlate(t *testing.T) {
	server := newMonitorServer().routes()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "red.png")
	if err != nil {
		t.Fatal(err)
	}
	source := image.NewRGBA(image.Rect(0, 0, 64, 36))
	for y := 0; y < 36; y++ {
		for x := 0; x < 64; x++ {
			source.SetRGBA(x, y, color.RGBA{220, 20, 30, 255})
		}
	}
	if err := png.Encode(part, source); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	upload := httptest.NewRequest(http.MethodPost, "/api/source", &body)
	upload.Header.Set("Content-Type", writer.FormDataContentType())
	uploadResponse := httptest.NewRecorder()
	server.ServeHTTP(uploadResponse, upload)
	if uploadResponse.Code != http.StatusOK {
		t.Fatalf("upload status = %d, body = %s", uploadResponse.Code, uploadResponse.Body.String())
	}

	frameRequest := httptest.NewRequest(http.MethodGet, "/api/frame?mode=original&w=320&h=180", nil)
	frameResponse := httptest.NewRecorder()
	server.ServeHTTP(frameResponse, frameRequest)
	img, err := png.Decode(bytes.NewReader(frameResponse.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	pixel := color.RGBAModel.Convert(img.At(160, 90)).(color.RGBA)
	if pixel.R < 180 || pixel.G > 60 || pixel.B > 70 {
		t.Errorf("uploaded plate pixel = %v, want red", pixel)
	}

	reset := httptest.NewRequest(http.MethodDelete, "/api/source", nil)
	resetResponse := httptest.NewRecorder()
	server.ServeHTTP(resetResponse, reset)
	if resetResponse.Code != http.StatusOK {
		t.Fatalf("reset status = %d", resetResponse.Code)
	}
}

func TestParamsAcceptInfinityAndBooleanAliases(t *testing.T) {
	values := url.Values{
		"lens":   {"prime85"},
		"focus":  {"inf"},
		"aspect": {"1.85"},
		"safe":   {"off"},
		"thirds": {"0"},
		"mask":   {"no"},
	}
	request := httptest.NewRequest(http.MethodGet, "/api/frame?"+values.Encode(), nil)
	params, mode, err := paramsFromRequest(request)
	if err != nil {
		t.Fatal(err)
	}
	if mode != "monitor" || params.Lens.FocalMM != 85 {
		t.Errorf("unexpected mode/lens: %s %.0f", mode, params.Lens.FocalMM)
	}
	if !strings.Contains(params.Aspect.String(), "1.85") {
		t.Errorf("aspect = %s", params.Aspect.String())
	}
	if params.SafeFrame || params.Thirds || params.Mask {
		t.Error("boolean aliases were not parsed")
	}
}
