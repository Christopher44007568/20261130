package terrain

const (
	WorldWidth  = 15000.0
	WorldDepth  = 10000.0
	GridWidth   = 241
	GridHeight  = 161
	OriginLon   = 122.180
	OriginLat   = 30.520
	VerticalExp = 1.55
)

const (
	MetersPerDegLat = 110574.0
)

var (
	MetersPerDegLon = 111320.0 * 0.8617
	LonMin          = OriginLon - (WorldWidth/2)/MetersPerDegLon
	LonMax          = OriginLon + (WorldWidth/2)/MetersPerDegLon
	LatMin          = OriginLat - (WorldDepth/2)/MetersPerDegLat
	LatMax          = OriginLat + (WorldDepth/2)/MetersPerDegLat
)

type Vertex struct {
	X, Y, Z       float64
	NX, NY, NZ    float64
	SurfaceU      float64
	SurfaceV      float64
	TexU          float64
	TexV          float64
	Height        float64
	Slope         float64
	Land          float64
	Shadow        float64
	Lon, Lat      float64
	GradientEast  float64
	GradientNorth float64
}

type Terrain struct {
	Verts   []Vertex
	Indices []uint32
	DX      float64
	DZ      float64
}
