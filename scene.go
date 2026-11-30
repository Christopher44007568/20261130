package main

func buildScene() *Scene {
	s := &Scene{}
	buildGround(s)
	buildBuilding(s)
	buildTree(s, -7.35, 7.55, 0.94, 0)
	buildTree(s, 7.55, 7.85, 0.91, 1)
	return s
}

func buildGround(s *Scene) {
	s.quadN(
		V(-55, 0, 70), V(55, 0, 70),
		V(55, 0, -55), V(-55, 0, -55),
		V(0, 1, 0), matGround)
}

func buildBuilding(s *Scene) {
	const (
		halfW  = 6.4
		frontZ = 3.0
		backZ  = -4.2
		height = 8.45
	)

	// The interior is deliberately visible through the glazing.
	s.verticalRectZ(-halfW+0.05, halfW-0.05, 0, height,
		backZ+0.25, V(0, 0, 1), matInterior)

	s.quadN(
		V(halfW, 0, frontZ), V(halfW, 0, backZ),
		V(halfW, height, backZ), V(halfW, height, frontZ),
		V(1, 0, 0), matWallSide)
	s.quadN(
		V(-halfW, 0, backZ), V(-halfW, 0, frontZ),
		V(-halfW, height, frontZ), V(-halfW, height, backZ),
		V(-1, 0, 0), matWallSide)
	s.quadN(
		V(halfW, 0, backZ), V(-halfW, 0, backZ),
		V(-halfW, height, backZ), V(halfW, height, backZ),
		V(0, 0, -1), matWallSide)

	buildFacade(s, halfW, height, frontZ)

	// Flat roof with a restrained overhang and a darker fascia.
	s.box(
		V(-halfW-0.28, height, backZ-0.24),
		V(halfW+0.28, height+0.34, frontZ+0.30),
		matRoofEdge, matRoof)

	// Entrance canopy and its four bronze posts.
	s.box(
		V(-halfW-0.10, 3.02, frontZ+0.04),
		V(halfW+0.10, 3.20, frontZ+1.18),
		matFrame, matFrame)
	for _, x := range []float64{-6.10, -2.10, 2.10, 6.10} {
		s.box(
			V(x-0.09, 0, frontZ+0.86),
			V(x+0.09, 3.04, frontZ+1.04),
			matFrame, matFrame)
	}
}

func buildFacade(s *Scene, halfW, height, z float64) {
	const (
		zoneL   = -6.04
		zoneR   = 6.04
		lowerY0 = 0.72
		lowerY1 = 2.92
		upperY0 = 4.14
		upperY1 = 7.52
		gap     = 0.13
		paneNum = 6
	)

	paneW := ((zoneR - zoneL) - float64(paneNum-1)*gap) / paneNum

	// Perimeter and spandrel wall bands leave real openings for the glass.
	s.verticalRectZ(-halfW, zoneL, 0, height+0.02, z, V(0, 0, 1), matWall)
	s.verticalRectZ(zoneR, halfW, 0, height+0.02, z, V(0, 0, 1), matWall)
	s.verticalRectZ(zoneL, zoneR, 0, lowerY0, z, V(0, 0, 1), matWall)
	s.verticalRectZ(zoneL, zoneR, lowerY1, upperY0, z, V(0, 0, 1), matWall)
	s.verticalRectZ(zoneL, zoneR, upperY1, height+0.02, z, V(0, 0, 1), matWall)

	for i := 0; i < paneNum; i++ {
		x0 := zoneL + float64(i)*(paneW+gap)
		x1 := x0 + paneW
		if i > 0 {
			gapX0 := x0 - gap
			s.verticalRectZ(gapX0, x0, lowerY0, upperY1, z,
				V(0, 0, 1), matFrame)
		}
		s.paneZ(x0+0.015, x1-0.015, lowerY0+0.015, lowerY1-0.015, z+0.012)
		s.paneZ(x0+0.015, x1-0.015, upperY0+0.015, upperY1-0.015, z+0.012)

		// Thin shadow-casting sills belong to opaque geometry.
		s.box(
			V(x0, lowerY0-0.06, z),
			V(x1, lowerY0+0.035, z+0.10),
			matFrame, matFrame)
		s.box(
			V(x0, upperY0-0.06, z),
			V(x1, upperY0+0.035, z+0.10),
			matFrame, matFrame)
	}

	// A crisp horizontal transom gives the facade its two-storey reading.
	s.box(
		V(zoneL-0.08, lowerY1+0.16, z),
		V(zoneR+0.08, lowerY1+0.40, z+0.12),
		matFrame, matFrame)
}

func buildTree(s *Scene, x, z, scale float64, variant int) {
	trunkH := 2.55 * scale
	s.prismY(x, z, 0.170*scale, 0, trunkH, 7, matTrunk)
	s.box(
		V(x-0.58*scale, 0, z-0.58*scale),
		V(x+0.58*scale, 0.16*scale, z+0.58*scale),
		matWallSide, matWallSide)

	crowns := []struct {
		dx, dy, dz float64
		r          Vec3
	}{
		{0.00, 3.35, 0.00, V(1.30, 1.30, 1.22)},
		{-0.78, 2.95, 0.18, V(0.96, 1.02, 0.92)},
		{0.72, 3.02, -0.18, V(1.04, 1.10, 0.96)},
		{-0.05, 4.08, 0.12, V(0.92, 0.82, 0.88)},
		{0.26, 2.60, 0.55, V(0.78, 0.88, 0.80)},
	}
	for i, crown := range crowns {
		mat := matLeafA
		if (i+variant)%2 == 1 {
			mat = matLeafB
		}
		center := V(
			x+crown.dx*scale,
			crown.dy*scale,
			z+crown.dz*scale,
		)
		radius := crown.r.Scale(scale)
		s.ellipsoid(center, radius, 5, 8, mat)
	}
}
