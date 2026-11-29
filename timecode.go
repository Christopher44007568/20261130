package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const framesPerDayBase = 24 * 60 * 60

func nominalFPS(fpsNumerator, fpsDenominator int) int {
	return int(math.Round(float64(fpsNumerator) / float64(fpsDenominator)))
}

func dropFrameCount(nominal int) int {
	return int(math.Round(float64(nominal) * 0.066666))
}

func ParseTimecode(tc string, fpsNumerator, fpsDenominator int, dropFrame bool) (int, error) {
	separator := ":"
	if dropFrame {
		separator = ";"
	}
	if len(tc) != 11 || tc[2] != ':' || tc[5] != ':' || tc[8] != separator[0] {
		kind := "non-drop"
		if dropFrame {
			kind = "drop-frame"
		}
		return 0, fmt.Errorf("timecode %q is not %s (HH:MM:SS%sFF)", tc, kind, separator)
	}
	parts := []string{tc[0:2], tc[3:5], tc[6:8], tc[9:11]}
	values := make([]int, 4)
	for i, part := range parts {
		value, err := strconv.Atoi(part)
		if err != nil {
			return 0, fmt.Errorf("timecode %q has a non-numeric field", tc)
		}
		values[i] = value
	}
	hour, minute, second, frame := values[0], values[1], values[2], values[3]
	nominal := nominalFPS(fpsNumerator, fpsDenominator)
	if nominal <= 0 {
		return 0, fmt.Errorf("invalid frame rate %d/%d", fpsNumerator, fpsDenominator)
	}
	if hour > 23 || minute > 59 || second > 59 || frame >= nominal {
		return 0, fmt.Errorf("timecode %q is outside its valid range at %d fps", tc, nominal)
	}

	dropped := dropFrameCount(nominal)
	if dropFrame && second == 0 && minute%10 != 0 && frame < dropped {
		return 0, fmt.Errorf("timecode %q labels a dropped frame", tc)
	}

	totalMinutes := hour*60 + minute
	frames := ((hour*60+minute)*60+second)*nominal + frame
	if dropFrame {
		frames -= dropped * (totalMinutes - totalMinutes/10)
	}
	return frames, nil
}

func FormatTimecode(frame, fpsNumerator, fpsDenominator int, dropFrame bool) (string, error) {
	if frame < 0 {
		return "", fmt.Errorf("negative frame number %d", frame)
	}
	nominal := nominalFPS(fpsNumerator, fpsDenominator)
	if nominal <= 0 {
		return "", fmt.Errorf("invalid frame rate %d/%d", fpsNumerator, fpsDenominator)
	}

	labelledFrame := frame
	if dropFrame {
		dropped := dropFrameCount(nominal)
		framesPerMinute := nominal*60 - dropped
		framesPer10Minutes := nominal*60*10 - dropped*9
		tenMinuteBlocks := frame / framesPer10Minutes
		remainder := frame % framesPer10Minutes
		labelledFrame += dropped * 9 * tenMinuteBlocks
		if remainder > dropped {
			labelledFrame += dropped * ((remainder - dropped) / framesPerMinute)
		}
	}

	frames := labelledFrame % nominal
	seconds := (labelledFrame / nominal) % 60
	minutes := (labelledFrame / (nominal * 60)) % 60
	hours := (labelledFrame / (nominal * 60 * 60)) % 24
	separator := ":"
	if dropFrame {
		separator = ";"
	}
	return fmt.Sprintf("%02d:%02d:%02d%s%02d", hours, minutes, seconds, separator, frames), nil
}

func MustFormatTimecode(frame, fpsNumerator, fpsDenominator int, dropFrame bool) string {
	tc, err := FormatTimecode(frame, fpsNumerator, fpsDenominator, dropFrame)
	if err != nil {
		panic(err)
	}
	return tc
}

func formatRate(fpsNumerator, fpsDenominator int) string {
	rate := float64(fpsNumerator) / float64(fpsDenominator)
	text := strconv.FormatFloat(rate, 'f', 2, 64)
	return strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
}
