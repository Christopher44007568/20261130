package main

// 房间与挑台尺寸集中在这里，便于调整构图。
const (
	roomW    = 8.0
	roomD    = 7.0
	roomH    = 5.0
	slabT    = 0.25
	galleryY = 3.0
	slabBot  = galleryY - slabT
	voidW    = 5.2
	voidD    = 5.2
)

// Scene 保存场景几何、材质编号与发光面板参数。
type Scene struct {
	mesh *Mesh
	mat  sceneMats
}

type sceneMats struct {
	floor, brick, plaster, underside, wood int
	metal, stair, ceil, light, column      int
	lightDisplay                           int
}

// BuildScene 构建场景；hideCeiling 用于俯视图，去掉顶板但保留顶灯，
// 否则唯一光源被一并删除会使俯视渲染全黑。
func BuildScene(hideCeiling bool, lightDisplayScale float64) *Scene {
	m := NewMesh()
	s := &Scene{mesh: m}
	s.mat.floor = m.AddMaterial(Material{Kind: kindLambert, Tex: texStone, Base: Vec3{0.62, 0.58, 0.52}, Rough: 0.35})
	s.mat.brick = m.AddMaterial(Material{Kind: kindLambert, Tex: texBrick, Rough: 0.9})
	s.mat.plaster = m.AddMaterial(Material{Kind: kindLambert, Tex: texPlaster, Base: Vec3{0.82, 0.80, 0.76}, Rough: 0.95})
	s.mat.underside = m.AddMaterial(Material{Kind: kindLambert, Tex: texUnderside, Base: Vec3{0.30, 0.28, 0.26}, Rough: 0.95})
	s.mat.wood = m.AddMaterial(Material{Kind: kindLambert, Tex: texWood, Base: Vec3{0.45, 0.28, 0.15}, Rough: 0.55})
	s.mat.metal = m.AddMaterial(Material{Kind: kindMetal, Tex: texMetal, Base: Vec3{0.16, 0.17, 0.19}, Rough: 0.28})
	s.mat.stair = m.AddMaterial(Material{Kind: kindLambert, Tex: texStone, Base: Vec3{0.55, 0.54, 0.52}, Rough: 0.5})
	s.mat.ceil = m.AddMaterial(Material{Kind: kindLambert, Tex: texCeil, Base: Vec3{0.85, 0.84, 0.82}, Rough: 0.95})
	s.mat.column = m.AddMaterial(Material{Kind: kindLambert, Tex: texBrick, Rough: 0.9})
	s.mat.light = m.AddMaterial(Material{
		Kind: kindLambert, Tex: texNone,
		Emission: Vec3{9.2, 8.7, 7.8},
	})
	s.mat.lightDisplay = s.mat.light

	s.buildShell(hideCeiling)
	s.buildGallery()
	s.buildColumn()
	s.buildStair()
	s.buildRailings()
	s.buildCeilingLight(lightDisplayScale)

	m.lightMaterialIndex = s.mat.light
	m.BuildBVH()
	return s
}

// buildShell 搭建四面墙、地面与天花板。
func (s *Scene) buildShell(hideCeiling bool) {
	m := s.mesh
	halfW, halfD := roomW/2, roomD/2
	// 地面（法线朝上）与天花板（法线朝下），均为零厚度单面，
	// 避免薄盒在掠射角下产生自遮挡。
	m.addQuad(
		Vec3{-halfW, 0, -halfD}, Vec3{halfW, 0, -halfD},
		Vec3{halfW, 0, halfD}, Vec3{-halfW, 0, halfD},
		s.mat.floor,
	)
	if !hideCeiling {
		m.addQuad(
			Vec3{-halfW, roomH, halfD}, Vec3{halfW, roomH, halfD},
			Vec3{halfW, roomH, -halfD}, Vec3{-halfW, roomH, -halfD},
			s.mat.ceil,
		)
	}
	// 四面墙的四边形绕序统一让法线指向室内。
	// 后墙（砖墙，纹理主角）：法线 +Z。
	m.addQuad(
		Vec3{-halfW, 0, -halfD}, Vec3{-halfW, roomH, -halfD},
		Vec3{halfW, roomH, -halfD}, Vec3{halfW, 0, -halfD},
		s.mat.brick,
	)
	// 前墙：法线 -Z。
	m.addQuad(
		Vec3{halfW, 0, halfD}, Vec3{halfW, roomH, halfD},
		Vec3{-halfW, roomH, halfD}, Vec3{-halfW, 0, halfD},
		s.mat.plaster,
	)
	// 左墙：法线 +X；右墙：法线 -X。
	m.addQuad(
		Vec3{-halfW, 0, halfD}, Vec3{-halfW, roomH, halfD},
		Vec3{-halfW, roomH, -halfD}, Vec3{-halfW, 0, -halfD},
		s.mat.plaster,
	)
	m.addQuad(
		Vec3{halfW, 0, -halfD}, Vec3{halfW, roomH, -halfD},
		Vec3{halfW, roomH, halfD}, Vec3{halfW, 0, halfD},
		s.mat.plaster,
	)
}

// buildGallery 用三块板组成 U 形挑台，每块分别指定底面材质。
func (s *Scene) buildGallery() {
	halfW, halfD := roomW/2, roomD/2
	sideW := (roomW - voidW) / 2
	// 后挑台（横跨整个房间宽度）。
	s.gallerySlab(Vec3{0, galleryY - slabT/2, -halfD + (roomD-voidD)/4},
		Vec3{roomW, slabT, (roomD - voidD) / 2})
	// 左右挑台，从后挑台前缘一直延伸到前墙。
	depth := halfD + (roomD-voidD)/4
	s.gallerySlab(Vec3{-halfW + sideW/2, galleryY - slabT/2, 0.25},
		Vec3{sideW, slabT, depth})
	s.gallerySlab(Vec3{halfW - sideW/2, galleryY - slabT/2, 0.25},
		Vec3{sideW, slabT, depth})
}

// gallerySlab 让同一块板的顶面用木地板、底面用暗混凝土，侧面用抹灰。
func (s *Scene) gallerySlab(center, size Vec3) {
	m := s.mesh
	h := size.Scale(0.5)
	top := center.Add(Vec3{0, h.Y, 0})
	bot := center.Sub(Vec3{0, h.Y, 0})
	// 用三个叠合的薄盒近似不同材质面，接缝在板厚内部不可见。
	m.addBox(bot.Add(Vec3{0, 0.01, 0}), Vec3{size.X, 0.02, size.Z}, s.mat.underside)
	m.addBox(top.Sub(Vec3{0, 0.01, 0}), Vec3{size.X, 0.02, size.Z}, s.mat.wood)
	m.addBox(center, Vec3{size.X - 0.04, slabT - 0.04, size.Z - 0.04}, s.mat.plaster)
}

// buildColumn 在挑空区中后部放一根通高方柱，增强遮挡与反弹层次。
func (s *Scene) buildColumn() {
	m := s.mesh
	m.addBox(Vec3{0.6, roomH / 2, -1.7}, Vec3{0.5, roomH, 0.5}, s.mat.column)
}

// buildStair 沿左墙布置 14 级台阶，通向左侧挑台。
func (s *Scene) buildStair() {
	m := s.mesh
	const (
		steps    = 14
		stairW   = 1.1
		xOuter   = -roomW/2 + 0.15
		zStart   = 2.9
		runTotal = 3.2
	)
	riser := galleryY / steps
	tread := runTotal / steps
	for i := 0; i < steps; i++ {
		h := riser * float64(i+1)
		zc := zStart - tread*float64(i) - tread/2
		m.addBox(
			Vec3{xOuter + stairW/2, h / 2, zc},
			Vec3{stairW, h, tread + 0.002},
			s.mat.stair,
		)
	}
	// 顶部休息平台，与左侧挑台齐平。
	m.addBox(Vec3{xOuter + stairW/2, galleryY - slabT/2, zStart - runTotal - 0.35},
		Vec3{stairW, slabT, 0.7}, s.mat.wood)
}

// buildRailings 在楼梯外侧与挑台挑空边缘布置金属立柱与扶手。
func (s *Scene) buildRailings() {
	m := s.mesh
	const (
		postR  = 0.028
		railR  = 0.035
		handH  = 0.95
		seg    = 10
		xOuter = -roomW/2 + 0.15
		stairW = 1.1
		zStart = 2.9
		runTot = 3.2
		steps  = 14
	)
	edgeX := xOuter + stairW + 0.03
	riser := galleryY / steps
	tread := runTot / steps
	postTop := func(i int) (Vec3, Vec3) {
		z := zStart - tread*float64(i)
		baseY := riser * float64(i)
		p0 := Vec3{edgeX, baseY, z}
		p1 := Vec3{edgeX, baseY + handH, z}
		return p0, p1
	}
	for i := 0; i <= steps; i += 2 {
		p0, p1 := postTop(i)
		m.addCylinder(p0, p1, postR, seg, s.mat.metal)
	}
	// 扶手随坡度倾斜，分两段连接相邻立柱顶端。
	for i := 0; i < steps; i += 2 {
		_, top0 := postTop(i)
		_, top1 := postTop(min(i+2, steps))
		m.addCylinder(top0, top1, railR, seg, s.mat.metal)
	}
	// 挑台挑空边缘的一圈栏杆（沿左、后、右三段）。
	halfD := roomD / 2
	edge := voidW / 2
	zBack := -halfD + (roomD-voidD)/2
	zFront := halfD - 0.1
	s.galleryEdgeRail(Vec3{-edge, galleryY, zBack}, Vec3{-edge, galleryY, zFront})
	s.galleryEdgeRail(Vec3{edge, galleryY, zBack}, Vec3{edge, galleryY, zFront})
	s.galleryEdgeRail(Vec3{-edge, galleryY, zBack}, Vec3{edge, galleryY, zBack})
}

// galleryEdgeRail 在两个端点之间均匀布置立柱并架设扶手。
func (s *Scene) galleryEdgeRail(p0, p1 Vec3) {
	m := s.mesh
	const postR, railR, handH = 0.028, 0.035, 0.95
	length := p1.Sub(p0).Len()
	count := max(2, int(length/0.9+0.5))
	for i := 0; i <= count; i++ {
		t := float64(i) / float64(count)
		base := p0.Lerp(p1, t)
		m.addCylinder(base, base.Add(Vec3{0, handH, 0}), postR, 10, s.mat.metal)
	}
	m.addCylinder(p0.Add(Vec3{0, handH, 0}), p1.Add(Vec3{0, handH, 0}), railR, 10, s.mat.metal)
}

// buildCeilingLight 在天花板嵌入唯一一盏暖色面积灯（俯视时隐藏天花板）。
func (s *Scene) buildCeilingLight(displayScale float64) {
	m := s.mesh
	cx, cz := 0.0, 0.6
	hw, hd := 1.0, 0.7
	y := roomH - 0.005
	corners := []Vec3{
		{cx - hw, y, cz + hd},
		{cx + hw, y, cz + hd},
		{cx + hw, y, cz - hd},
		{cx - hw, y, cz - hd},
	}
	// 全强度发光三角形始终存在并登记为光源，仅参与照明采样。
	m.addQuad(corners[0], corners[1], corners[2], corners[3], s.mat.light)
}
