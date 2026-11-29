package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	app, err := newApplication()
	if err != nil {
		t.Fatalf("newApplication: %v", err)
	}
	return app.routes()
}

func TestSceneShotOrderAndCodes(t *testing.T) {
	s := buildScene()
	if err := validateScene(s); err != nil {
		t.Fatalf("validateScene: %v", err)
	}
	if len(s.Shots) != 6 {
		t.Fatalf("got %d shots, want 6", len(s.Shots))
	}
	for _, sh := range s.Shots {
		if sh.PathD == "" || sh.FramePathD == "" || sh.FovD == "" {
			t.Errorf("%s is missing a movement path or field of view", sh.Code)
		}
		if sh.OcclusionDetail == "" || len(sh.BoardActors) == 0 || len(sh.MapActors) == 0 {
			t.Errorf("%s is missing occlusion or cast data", sh.Code)
		}
	}
}

func TestIndexRendersThreeAlignedViewsPerShot(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	testHandler(t).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("content type = %q", got)
	}

	body := rec.Body.String()
	for i := 1; i <= 6; i++ {
		code := "S0" + string(rune('0'+i))
		if got := strings.Count(body, `data-code="`+code+`"`); got != 3 {
			t.Errorf("%s rendered %d view frames, want 3", code, got)
		}
		if got := strings.Count(body, `data-jump="`+code+`"`); got != 1 {
			t.Errorf("%s rendered %d motion jumps, want 1", code, got)
		}
	}

	order := regexp.MustCompile(`data-shot="(S\d\d)"`).FindAllStringSubmatch(body, -1)
	if len(order) != 6 {
		t.Fatalf("rendered %d shot rows, want 6", len(order))
	}
	for i, match := range order {
		want := "S0" + string(rune('1'+i))
		if match[1] != want {
			t.Errorf("row %d = %s, want %s", i+1, match[1], want)
		}
	}
}

func TestSceneAPIAndStaticAssets(t *testing.T) {
	handler := testHandler(t)

	apiReq := httptest.NewRequest(http.MethodGet, "/api/scene", nil)
	apiRec := httptest.NewRecorder()
	handler.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusOK {
		t.Fatalf("API status = %d", apiRec.Code)
	}
	var payload struct {
		Shots []struct {
			Code string
		}
	}
	if err := json.Unmarshal(apiRec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode API: %v", err)
	}
	if len(payload.Shots) != 6 {
		t.Fatalf("API returned %d shots, want 6", len(payload.Shots))
	}

	cssReq := httptest.NewRequest(http.MethodGet, "/static/styles.css", nil)
	cssRec := httptest.NewRecorder()
	handler.ServeHTTP(cssRec, cssReq)
	if cssRec.Code != http.StatusOK {
		t.Fatalf("CSS status = %d", cssRec.Code)
	}
	css, _ := io.ReadAll(cssRec.Body)
	if !strings.Contains(string(css), "grid-template-columns: 88px repeat(3") {
		t.Fatal("aligned shot-table grid rule is missing")
	}
}
