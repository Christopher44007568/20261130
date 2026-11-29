package main

import "testing"

func TestDropFrameTimecode(t *testing.T) {
	tests := []struct {
		frame    int
		timecode string
	}{
		{107892, "01:00:00;00"},
		{108252, "01:00:12;00"},
		{108432, "01:00:18;00"},
		{109812, "01:01:04;02"},
		{17982, "00:10:00;00"},
	}
	for _, test := range tests {
		got, err := FormatTimecode(test.frame, 30000, 1001, true)
		if err != nil {
			t.Fatalf("FormatTimecode(%d): %v", test.frame, err)
		}
		if got != test.timecode {
			t.Errorf("FormatTimecode(%d) = %q, want %q", test.frame, got, test.timecode)
		}
		parsed, err := ParseTimecode(test.timecode, 30000, 1001, true)
		if err != nil {
			t.Fatalf("ParseTimecode(%q): %v", test.timecode, err)
		}
		if parsed != test.frame {
			t.Errorf("ParseTimecode(%q) = %d, want %d", test.timecode, parsed, test.frame)
		}
	}
}

func TestDropFrameSkipsInvalidLabels(t *testing.T) {
	for _, tc := range []string{"00:01:00;00", "00:01:00;01", "01:23:00;01"} {
		if _, err := ParseTimecode(tc, 30000, 1001, true); err == nil {
			t.Errorf("ParseTimecode(%q) accepted a dropped label", tc)
		}
	}
	for _, tc := range []string{"00:01:00;02", "00:10:00;00", "01:00:00;00"} {
		if _, err := ParseTimecode(tc, 30000, 1001, true); err != nil {
			t.Errorf("ParseTimecode(%q): %v", tc, err)
		}
	}
}

func TestNonDropTimecode(t *testing.T) {
	frame, err := ParseTimecode("01:00:00:00", 30, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if frame != 108000 {
		t.Fatalf("start frame = %d, want 108000", frame)
	}
	got, err := FormatTimecode(frame+360, 30, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if got != "01:00:12:00" {
		t.Errorf("timecode = %q, want 01:00:12:00", got)
	}
}

func TestClipTimecodeMatchesRenderedFrames(t *testing.T) {
	clip, err := LoadClip("metadata/A014_C003.json")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		offset int
		tc     string
	}{
		{0, "01:00:00;00"},
		{360, "01:00:12;00"},
		{540, "01:00:18;00"},
	}
	for _, test := range tests {
		got, err := clip.TimecodeAt(test.offset)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.tc {
			t.Errorf("frame %d timecode = %q, want %q", test.offset, got, test.tc)
		}
	}
	if got := clip.DurationTimecode(); got != "00:01:04;02" {
		t.Errorf("duration timecode = %q, want 00:01:04;02", got)
	}
}
