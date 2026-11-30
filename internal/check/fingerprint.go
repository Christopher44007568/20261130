package check

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	"roomcheck/internal/geom"
)

// Fingerprint hashes the ordered room contour so callers can prove that a
// repair run never altered the outer wall.
func Fingerprint(poly []geom.Vec2) string {
	var b strings.Builder
	for _, p := range poly {
		b.WriteString(strconv.FormatFloat(p.X, 'g', -1, 64))
		b.WriteByte(',')
		b.WriteString(strconv.FormatFloat(p.Y, 'g', -1, 64))
		b.WriteByte(';')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:12])
}
