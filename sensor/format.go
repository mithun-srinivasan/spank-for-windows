package sensor

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	tagPCM        = 1
	tagFloat      = 3
	tagExtensible = 0xFFFE
)

// format is the part of a WAVEFORMATEX needed to read samples.
type format struct {
	tag        uint16
	bits       uint16
	blockAlign int // bytes per frame, all channels
}

// parseFormat decodes a WAVEFORMATEX, or a WAVEFORMATEXTENSIBLE, as laid out in
// memory by Windows.
func parseFormat(b []byte) (format, error) {
	if len(b) < 16 {
		return format{}, fmt.Errorf("audio format header is only %d bytes", len(b))
	}
	f := format{
		tag:        binary.LittleEndian.Uint16(b),
		blockAlign: int(binary.LittleEndian.Uint16(b[12:])),
		bits:       binary.LittleEndian.Uint16(b[14:]),
	}
	if f.tag == tagExtensible {
		if len(b) < 26 {
			return format{}, fmt.Errorf("extensible audio format is only %d bytes", len(b))
		}
		// The first two bytes of the SubFormat GUID are the real tag.
		f.tag = binary.LittleEndian.Uint16(b[24:])
	}
	ok := f.tag == tagFloat && f.bits == 32 ||
		f.tag == tagPCM && (f.bits == 16 || f.bits == 24 || f.bits == 32)
	if !ok || f.blockAlign == 0 {
		return format{}, fmt.Errorf("unsupported microphone format (tag %d, %d-bit)", f.tag, f.bits)
	}
	return f, nil
}

// peak returns the loudest absolute sample in b, across all channels, as 0..1.
func (f format) peak(b []byte) float64 {
	size := int(f.bits / 8)
	var p float64
	for ; len(b) >= size; b = b[size:] {
		var v float64
		switch {
		case f.tag == tagFloat:
			v = float64(math.Float32frombits(binary.LittleEndian.Uint32(b)))
		case size == 2:
			v = float64(int16(binary.LittleEndian.Uint16(b))) / (1 << 15)
		case size == 3:
			v = float64(int32(uint32(b[0])<<8|uint32(b[1])<<16|uint32(b[2])<<24)) / (1 << 31)
		default:
			v = float64(int32(binary.LittleEndian.Uint32(b))) / (1 << 31)
		}
		// A NaN sample fails this comparison and is skipped.
		if v = math.Abs(v); v > p {
			p = v
		}
	}
	return min(p, 1)
}
