package toolpath

import "math"

// Vec3 uses millimetres in machine coordinates: X and Y are planar, Z points up.
type Vec3 struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type Bounds struct {
	Min Vec3 `json:"min"`
	Max Vec3 `json:"max"`
}

type Fixture struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Box   Bounds `json:"box"`
	Color string `json:"color"`
}

type Tool struct {
	Radius      float64 `json:"radius"`
	Diameter    float64 `json:"diameter"`
	RibbonWidth float64 `json:"ribbonWidth"`
	Clearance   float64 `json:"clearance"`
	Flutes      int     `json:"flutes"`
}

type Point struct {
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
	Ax        float64 `json:"ax"`
	Ay        float64 `json:"ay"`
	Az        float64 `json:"az"`
	Nx        float64 `json:"nx"`
	Ny        float64 `json:"ny"`
	Nz        float64 `json:"nz"`
	Distance  float64 `json:"s"`
	Pass      int     `json:"pass"`
	CutDir    int     `json:"cutDir"`
	Rapid     bool    `json:"rapid"`
	Lifted    bool    `json:"lifted"`
	Gouge     float64 `json:"gouge"`
	Clearance float64 `json:"clearance"`
}

type SharpTurn struct {
	Index     int     `json:"index"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
	Angle     float64 `json:"angle"`
	AxisSwing float64 `json:"axisSwing"`
	Radius    float64 `json:"radius"`
	Pass      int     `json:"pass"`
}

type Gouge struct {
	Index  int     `json:"index"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Depth  float64 `json:"depth"`
	Radius float64 `json:"radius"`
	Pass   int     `json:"pass"`
}

type SurfaceVertex struct {
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Z       float64 `json:"z"`
	CutDir  int     `json:"cutDir"`
	Engaged float64 `json:"engaged"`
	Nx      float64 `json:"nx"`
	Ny      float64 `json:"ny"`
	Nz      float64 `json:"nz"`
}

type Surface struct {
	Nx       int             `json:"nx"`
	Ny       int             `json:"ny"`
	Vertices []SurfaceVertex `json:"vertices"`
}

type Stats struct {
	PathLength       float64 `json:"pathLength"`
	CuttingLength    float64 `json:"cuttingLength"`
	RapidLength      float64 `json:"rapidLength"`
	PassCount        int     `json:"passCount"`
	SharpTurnCount   int     `json:"sharpTurnCount"`
	GougeCount       int     `json:"gougeCount"`
	MaxGouge         float64 `json:"maxGouge"`
	MinClearance     float64 `json:"minClearance"`
	FixtureCollision bool    `json:"fixtureCollision"`
	MaxAxisTilt      float64 `json:"maxAxisTilt"`
	Status           string  `json:"status"`
}

type Simulation struct {
	Title       string      `json:"title"`
	Operation   string      `json:"operation"`
	GeneratedAt string      `json:"generatedAt"`
	Workpiece   Bounds      `json:"workpiece"`
	Table       Bounds      `json:"table"`
	Fixtures    []Fixture   `json:"fixtures"`
	Tool        Tool        `json:"tool"`
	Path        []Point     `json:"path"`
	SharpTurns  []SharpTurn `json:"sharpTurns"`
	Gouges      []Gouge     `json:"gouges"`
	Surface     Surface     `json:"surface"`
	Stats       Stats       `json:"stats"`
	Palette     Palette     `json:"palette"`
}

type Palette struct {
	Forward string `json:"forward"`
	Reverse string `json:"reverse"`
	Rapid   string `json:"rapid"`
	Axis    string `json:"axis"`
	Gouge   string `json:"gouge"`
	Fixture string `json:"fixture"`
}

func add(a, b Vec3) Vec3         { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func sub(a, b Vec3) Vec3         { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func mul(a Vec3, s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }

func dot(a, b Vec3) float64 {
	return a.X*b.X + a.Y*b.Y + a.Z*b.Z
}

func cross(a, b Vec3) Vec3 {
	return Vec3{
		a.Y*b.Z - a.Z*b.Y,
		a.Z*b.X - a.X*b.Z,
		a.X*b.Y - a.Y*b.X,
	}
}

func norm(a Vec3) Vec3 {
	length := dot(a, a)
	if length == 0 {
		return Vec3{Z: 1}
	}
	return mul(a, 1/math.Sqrt(length))
}
