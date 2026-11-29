package museum

// 三层深度平面。z 越大离相机越远，视差位移越小。
const (
	DepthForeground = 2.0
	DepthMiddle     = 5.5
	DepthBackground = 10.0
)

// 画面与视差参数。
const (
	FrameW = 960
	FrameH = 600
	// 每层离屏画布在横向预留的视差余量，相机扫动时不会露出空边。
	ParallaxPadX = 360
)

// RGBA 是预乘无关的直色 alpha 颜色，a 取 0..255。
type RGBA struct {
	R, G, B, A uint8
}

// Layer 是一个独立深度平面的绘制结果与几何元数据。
type Layer struct {
	Name  string
	Depth float64
	// Img 为带 alpha 的离屏层图，宽度 = FrameW + 2*ParallaxPadX。
	Img *Image
}

// Point 为画布坐标点。
type Point struct {
	X, Y float64
}

// Camera 描述一次取景：相机只沿世界 x 轴平移。
type Camera struct {
	X float64
}

// WallDark 返回展厅环境底色，供不透明输出填充。
func WallDark() RGBA { return colWallDark }
