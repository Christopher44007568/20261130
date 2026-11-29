package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math"
	"net/http"
	"sort"
	"time"
)

type roughnessLayer struct {
	Index     int     `json:"index"`
	Roughness float64 `json:"roughness"`
	Label     string  `json:"label"`
}

type sceneInfo struct {
	GeneratedAt string `json:"generatedAt"`
	Environment struct {
		Width   int              `json:"width"`
		Height  int              `json:"height"`
		Layers  []roughnessLayer `json:"layers"`
		DataURL string           `json:"dataUrl"`
		Image   string           `json:"image"`
	} `json:"environment"`
	Capture struct {
		Image       string  `json:"image"`
		Size        int     `json:"size"`
		GrayCard    string  `json:"grayCard"`
		GrayValue   float64 `json:"grayValue"`
		TargetValue float64 `json:"targetValue"`
		Scale       float64 `json:"scale"`
		EV          float64 `json:"ev"`
	} `json:"capture"`
	Stats struct {
		Peak          float64 `json:"peak"`
		RangeStops    float64 `json:"rangeStops"`
		PureWhite     int     `json:"pureWhite"`
		SpherePixels  int     `json:"spherePixels"`
		EnvelopeBytes int     `json:"envelopeBytes"`
	} `json:"stats"`
	Histogram []float64 `json:"histogram"`
}

type application struct {
	source      *envMap
	captured    *envMap
	sphere      *sphereCapture
	layers      []*envMap
	alignScale  float64
	grayValue   float64
	info        sceneInfo
	envBinary   []byte
	envLayerPNG [][]byte
	spherePNG   []byte
	envPNG      []byte
	grayCardPNG []byte
}

func buildApplication() (*application, error) {
	app := &application{}

	app.source = buildStudioEnvironment(defaultEnvWidth, defaultEnvHeight)
	app.sphere = renderSphereCapture(app.source, captureSize)
	app.captured = unwrapSphere(app.sphere, app.source, defaultEnvWidth, defaultEnvHeight)

	app.grayValue = grayCardValue(app.captured)
	if app.grayValue < 1e-8 {
		return nil, fmt.Errorf("gray card produced no signal")
	}
	app.alignScale = 0.18 / app.grayValue
	app.layers = buildRoughnessChain(app.captured)

	spherePreview := renderSpherePreview(app.sphere, app.alignScale*1.18)
	envPreview := renderEnvPreview(app.captured, app.alignScale*1.04)
	grayCard := renderGrayCard(1)

	var err error
	if app.spherePNG, err = encodePNG(spherePreview); err != nil {
		return nil, err
	}
	if app.envPNG, err = encodePNG(envPreview); err != nil {
		return nil, err
	}
	for _, layer := range app.layers {
		preview := renderEnvPreview(layer, app.alignScale*1.04)
		encoded, encodeErr := encodePNG(preview)
		if encodeErr != nil {
			return nil, encodeErr
		}
		app.envLayerPNG = append(app.envLayerPNG, encoded)
	}
	if app.grayCardPNG, err = encodePNG(grayCard); err != nil {
		return nil, err
	}
	app.envBinary = encodeEnvironmentLayers(app.layers)

	app.info.GeneratedAt = time.Now().UTC().Format(time.RFC3339)
	app.info.Environment.Width = app.captured.width
	app.info.Environment.Height = app.captured.height
	app.info.Environment.DataURL = "/api/environment.f32"
	app.info.Environment.Image = "/api/environment.png"
	for i, roughness := range roughnessLevels {
		app.info.Environment.Layers = append(app.info.Environment.Layers, roughnessLayer{
			Index:     i,
			Roughness: roughness,
			Label:     fmt.Sprintf("R%02d", int(math.Round(roughness*100))),
		})
	}
	app.info.Capture.Image = "/api/sphere.png"
	app.info.Capture.Size = captureSize
	app.info.Capture.GrayCard = "/api/gray-card.png"
	app.info.Capture.GrayValue = app.grayValue
	app.info.Capture.TargetValue = 0.18
	app.info.Capture.Scale = app.alignScale
	app.info.Capture.EV = math.Log2(app.alignScale)
	app.info.Stats.Peak = peakLuminance(app.captured)
	app.info.Stats.RangeStops = highlightRange(app.captured)
	app.info.Stats.PureWhite = countPureWhite(spherePreview) + countPureWhite(envPreview)
	app.info.Stats.SpherePixels = captureSize * captureSize
	app.info.Stats.EnvelopeBytes = len(app.envBinary)
	app.info.Histogram = logHistogram(app.captured, 56)

	return app, nil
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func encodeEnvironmentLayers(layers []*envMap) []byte {
	if len(layers) == 0 {
		return nil
	}
	w, h := layers[0].width, layers[0].height
	out := make([]byte, len(layers)*w*h*16)
	offset := 0
	for _, layer := range layers {
		for _, c := range layer.pixels {
			binary.LittleEndian.PutUint32(out[offset:], math.Float32bits(float32(c.r)))
			binary.LittleEndian.PutUint32(out[offset+4:], math.Float32bits(float32(c.g)))
			binary.LittleEndian.PutUint32(out[offset+8:], math.Float32bits(float32(c.b)))
			binary.LittleEndian.PutUint32(out[offset+12:], math.Float32bits(1))
			offset += 16
		}
	}
	return out
}

func peakLuminance(env *envMap) float64 {
	peak := 0.0
	for _, c := range env.pixels {
		peak = math.Max(peak, luma(c))
	}
	return peak
}

func highlightRange(env *envMap) float64 {
	var values []float64
	for _, c := range env.pixels {
		values = append(values, luma(c))
	}
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	low := values[len(values)/100]
	if low < 1e-6 {
		low = 1e-4
	}
	return math.Log2(peakLuminance(env) / low)
}

func logHistogram(env *envMap, bins int) []float64 {
	hist := make([]float64, bins)
	peak := math.Max(0.0001, peakLuminance(env))
	lo := math.Log2(0.00005)
	hi := math.Log2(peak)
	for _, c := range env.pixels {
		l := math.Max(1e-8, luma(c))
		t := (math.Log2(l) - lo) / (hi - lo)
		index := int(clamp(t, 0, 0.9999) * float64(bins))
		hist[index]++
	}
	maxCount := 1.0
	for _, v := range hist {
		maxCount = math.Max(maxCount, v)
	}
	for i := range hist {
		hist[i] = math.Sqrt(hist[i] / maxCount)
	}
	return hist
}

func countPureWhite(img image.Image) int {
	b := img.Bounds()
	count := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r >= 0xf8f8 && g >= 0xf8f8 && bl >= 0xf8f8 {
				count++
			}
		}
	}
	return count
}

func (app *application) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/scene", app.handleScene)
	mux.HandleFunc("/api/environment.f32", app.handleEnvironmentData)
	mux.HandleFunc("/api/environment.png", app.handleEnvironmentImage)
	mux.HandleFunc("/api/sphere.png", app.handleSphereImage)
	mux.HandleFunc("/api/gray-card.png", app.handleGrayCard)
	mux.Handle("/", webHandler())
	return mux
}

func (app *application) handleScene(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(app.info)
}

func (app *application) handleEnvironmentData(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(app.envBinary)))
	_, _ = w.Write(app.envBinary)
}

func imageHandler(data []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(data)))
		_, _ = w.Write(data)
	}
}

func (app *application) handleEnvironmentImage(w http.ResponseWriter, r *http.Request) {
	level := 0
	if raw := r.URL.Query().Get("level"); raw != "" {
		_, _ = fmt.Sscanf(raw, "%d", &level)
	}
	if level < 0 || level >= len(app.envLayerPNG) {
		level = 0
	}
	imageHandler(app.envLayerPNG[level])(w, r)
}

func (app *application) handleSphereImage(w http.ResponseWriter, r *http.Request) {
	imageHandler(app.spherePNG)(w, r)
}

func (app *application) handleGrayCard(w http.ResponseWriter, r *http.Request) {
	imageHandler(app.grayCardPNG)(w, r)
}
