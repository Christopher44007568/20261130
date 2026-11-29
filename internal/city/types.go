package city

import "math"

// Vec2 is a horizontal city coordinate in metres. Z points north.
type Vec2 struct {
	X float64 `json:"x"`
	Z float64 `json:"z"`
}

type RawBuilding struct {
	ID        string
	BlockID   string
	Footprint []Vec2
	RawHeight float64
	Style     string
}

type Anomaly struct {
	Kind      string  `json:"kind"`
	Reason    string  `json:"reason"`
	RawHeight float64 `json:"rawHeight"`
	Severity  float64 `json:"severity"`
}

type Building struct {
	ID        string   `json:"id"`
	BlockID   string   `json:"blockId"`
	Footprint []Vec2   `json:"footprint"`
	Height    float64  `json:"height"`
	RawHeight float64  `json:"rawHeight"`
	Style     string   `json:"style"`
	Flags     []string `json:"flags,omitempty"`
	Anomaly   *Anomaly `json:"anomaly,omitempty"`
	Center    Vec2     `json:"center"`
	Area      float64  `json:"area"`
}

type Block struct {
	ID        string   `json:"id"`
	Column    int      `json:"column"`
	Row       int      `json:"row"`
	Center    Vec2     `json:"center"`
	Size      float64  `json:"size"`
	Kind      string   `json:"kind"`
	Buildings []string `json:"buildings"`
}

type Stats struct {
	Buildings  int     `json:"buildings"`
	Blocks     int     `json:"blocks"`
	Anomalies  int     `json:"anomalies"`
	Dropped    int     `json:"dropped"`
	RawMax     float64 `json:"rawMax"`
	CleanedMax float64 `json:"cleanedMax"`
	Median     float64 `json:"median"`
	Limit      float64 `json:"limit"`
	Clamped    int     `json:"clamped"`
	Fallback   int     `json:"fallback"`
}

type LODPolicy struct {
	HighRatio   float64 `json:"highRatio"`
	MediumRatio float64 `json:"mediumRatio"`
	Hysteresis  float64 `json:"hysteresis"`
}

type Model struct {
	Name        string     `json:"name"`
	District    string     `json:"district"`
	Units       string     `json:"units"`
	ColumnCount int        `json:"columnCount"`
	RowCount    int        `json:"rowCount"`
	BlockPitch  float64    `json:"blockPitch"`
	StreetWidth float64    `json:"streetWidth"`
	Blocks      []Block    `json:"blocks"`
	Buildings   []Building `json:"buildings"`
	Stats       Stats      `json:"stats"`
	LODPolicy   LODPolicy  `json:"lodPolicy"`
}

const (
	TierLow    = 0
	TierMedium = 1
	TierHigh   = 2
)

// CopyFootprint returns an independent, finite polygon. It does not guess at
// invalid coordinates: the model generator only emits finite footprints.
func CopyFootprint(points []Vec2) []Vec2 {
	out := make([]Vec2, 0, len(points))
	for _, p := range points {
		if math.IsNaN(p.X) || math.IsInf(p.X, 0) || math.IsNaN(p.Z) || math.IsInf(p.Z, 0) {
			continue
		}
		out = append(out, p)
	}
	return out
}
