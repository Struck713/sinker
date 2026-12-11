package webhook

import (
	"fmt"
	"strconv"
	"strings"
)

type Color int32

// silently fails
func ColorFromHex(hex string) Color {
	// Remove leading '#' or '0x' if present
	cleaned := strings.TrimPrefix(hex, "#")
	cleaned = strings.TrimPrefix(cleaned, "0x")
	cleaned = strings.TrimPrefix(cleaned, "0X")

	// Parse as base-16 unsigned 32-bit integer
	val, err := strconv.ParseUint(cleaned, 16, 32)
	if err != nil {
		return 0
	}
	return Color(val)
}

func (c Color) ToHexColor() string {
	return fmt.Sprintf("#%06X", c&0xFFFFFF)
}
