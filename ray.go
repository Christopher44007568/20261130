package main

// Ray 表示一条从 Origin 沿 Dir 的光线，t 为传播距离。
type Ray struct {
	Origin Vec3
	Dir    Vec3
}

func (r Ray) At(t float64) Vec3 {
	return r.Origin.Add(r.Dir.Scale(t))
}

// 材质种类：漫反射（朗伯体）与金属（带粗糙度的微表面反射）。
const (
	kindLambert = iota
	kindMetal
)

// 程序化纹理编号，由命中点与法线现场计算，不读取任何外部贴图。
const (
	texNone = iota
	texBrick
	texPlaster
	texUnderside
	texWood
	texStone
	texMetal
	texCeil
)

type Material struct {
	Kind     int
	Tex      int
	Base     Vec3 // 朗伯体反照率 / 金属 F0 色调
	Rough    float64
	Emission Vec3 // 仅发光面使用
}

// HitRecord 记录一次相交的全部信息。
type HitRecord struct {
	Point  Vec3
	Normal Vec3 // 始终朝向光线一侧
	T      float64
	Mat    int
	Front  bool
	Tri    int
}
