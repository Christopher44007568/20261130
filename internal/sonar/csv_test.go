package sonar

import (
	"math"
	"strings"
	"testing"
)

func TestReadCSVWithAliasesAndPose(t *testing.T) {
	input := "\ufeffslant_range;azimuth_deg;elevation_deg;echo;sensor_x;sensor_y;sensor_z;heading_deg\n" +
		"10;90;30;42;1;2;-3;90\n"
	samples, err := ReadCSV(strings.NewReader(input), AngleAuto)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 1 {
		t.Fatalf("got %d samples, want 1", len(samples))
	}
	s := samples[0]
	if s.Range != 10 || s.Intensity != 42 {
		t.Fatalf("range/intensity = %g/%g", s.Range, s.Intensity)
	}
	if math.Abs(s.Azimuth-math.Pi/2) > 1e-9 || math.Abs(s.Elevation-math.Pi/6) > 1e-9 {
		t.Fatalf("angles were not converted to radians: %g, %g", s.Azimuth, s.Elevation)
	}
	if s.Pose.X != 1 || s.Pose.Y != 2 || s.Pose.Z != -3 || math.Abs(s.Pose.Heading-math.Pi/2) > 1e-9 {
		t.Fatalf("pose mismatch: %+v", s.Pose)
	}
}

func TestReadCSVAutoDetectsRadianHeader(t *testing.T) {
	input := "range,azimuth_rad,elevation_rad,intensity\n5,1.5,-0.4,12\n"
	samples, err := ReadCSV(strings.NewReader(input), AngleAuto)
	if err != nil {
		t.Fatal(err)
	}
	if samples[0].Azimuth != 1.5 || samples[0].Elevation != -0.4 {
		t.Fatalf("radian header was rescaled: %+v", samples[0])
	}
}

func TestReadCSVMissingColumn(t *testing.T) {
	_, err := ReadCSV(strings.NewReader("range,azimuth,intensity\n5,0,12\n"), AngleDegrees)
	if err == nil || !strings.Contains(err.Error(), "elevation") {
		t.Fatalf("error = %v, want missing elevation", err)
	}
}

func TestReadCSVSkipsRowsWithEmptyRequiredValues(t *testing.T) {
	input := "range,azimuth,elevation,intensity\n5,0,-30,10\n,1,-30,10\n6,0,-20,12\n"
	samples, err := ReadCSV(strings.NewReader(input), AngleDegrees)
	if err != nil {
		t.Fatal(err)
	}
	if len(samples) != 2 {
		t.Fatalf("got %d samples, want 2", len(samples))
	}
}
