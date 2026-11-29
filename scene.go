package main

import "fmt"

type Harness struct {
	Name   string
	Points []Vec3
	Radius float64
	Color  string
}

type Component struct {
	Name  string
	Min   Vec3
	Max   Vec3
	Color string
}

type CabinetScene struct {
	Name       string
	BoundsMin  Vec3
	BoundsMax  Vec3
	Ports      map[string]Port
	PortOrder  []string
	Capsules   []Capsule
	Boxes      []Box
	Harnesses  []Harness
	Components []Component
}

func demoScene() CabinetScene {
	from := Port{
		ID:       "PSU-P1",
		Position: V(-0.36, -0.10, 0.10),
		Axis:     V(1, 0, 0),
	}
	to := Port{
		ID:       "MB-J7",
		Position: V(0.33, 0.07, 0.33),
		Axis:     V(1, 0, 0),
	}
	harnesses := []Harness{
		{
			Name:   "H2-LOOM",
			Points: []Vec3{V(-0.27, -0.17, 0.10), V(-0.05, 0.02, 0.10)},
			Radius: 0.009,
			Color:  "#e6a23c",
		},
		{
			Name:   "H4-SENSE",
			Points: []Vec3{V(-0.30, 0.20, 0.06), V(-0.05, 0.20, 0.34), V(0.25, 0.20, 0.50)},
			Radius: 0.011,
			Color:  "#d07adf",
		},
		{
			Name:   "H8-FAN",
			Points: []Vec3{V(0.06, -0.20, 0.42), V(0.06, 0.22, 0.42)},
			Radius: 0.008,
			Color:  "#78b7e8",
		},
	}
	var capsules []Capsule
	for _, h := range harnesses {
		for i := 0; i+1 < len(h.Points); i++ {
			capsules = append(capsules, Capsule{
				Name:   fmt.Sprintf("%s-%d", h.Name, i+1),
				A:      h.Points[i],
				B:      h.Points[i+1],
				Radius: h.Radius,
				Color:  h.Color,
			})
		}
	}
	boxes := []Box{
		{
			Name:  "RIB-L2",
			Min:   V(-0.30, 0.15, 0.02),
			Max:   V(-0.05, 0.22, 0.56),
			Color: "#536778",
		},
		{
			Name:  "BRACKET-R",
			Min:   V(0.14, -0.18, 0.05),
			Max:   V(0.25, -0.10, 0.27),
			Color: "#536778",
		},
	}
	return CabinetScene{
		Name:      "W12-HV",
		BoundsMin: V(-0.44, -0.28, 0),
		BoundsMax: V(0.44, 0.28, 0.60),
		Ports:     map[string]Port{from.ID: from, to.ID: to},
		PortOrder: []string{from.ID, to.ID},
		Capsules:  capsules,
		Boxes:     boxes,
		Harnesses: harnesses,
		Components: []Component{
			{Name: "PSU", Min: V(-0.42, -0.22, 0.02), Max: V(-0.26, 0.08, 0.22), Color: "#2f4858"},
			{Name: "MB", Min: V(0.16, -0.18, 0.02), Max: V(0.40, 0.22, 0.30), Color: "#264653"},
		},
	}
}

func demoRequest(scene CabinetScene) RouteRequest {
	return RouteRequest{
		Cable:       scene.Name,
		From:        scene.Ports["PSU-P1"],
		To:          scene.Ports["MB-J7"],
		CableRadius: 0.007,
		Clearance:   0.0025,
		MaxLength:   1.45,
		MaxReroutes: 8,
		Via: []Vec3{
			V(-0.15, -0.10, 0.10),
			V(-0.15, 0.07, 0.10),
			V(-0.15, 0.07, 0.33),
			V(0.02, 0.07, 0.33),
		},
		Config: PathConfig{
			MinBendRadius:     0.060,
			DesiredBendRadius: 0.068,
			SampleStep:        0.0025,
			EndpointLead:      0.04,
			NearConnectorZone: 0.05,
		},
	}
}
