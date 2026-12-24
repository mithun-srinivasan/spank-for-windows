package sensor

import (
	"encoding/binary"
	"math"
	"testing"
)

func header(tag, channels, bits uint16) []byte {
	b := make([]byte, 40)
	binary.LittleEndian.PutUint16(b, tag)
	binary.LittleEndian.PutUint16(b[2:], channels)
	binary.LittleEndian.PutUint16(b[12:], channels*bits/8)
	binary.LittleEndian.PutUint16(b[14:], bits)
	return b
}

func TestParseFormat(t *testing.T) {
	mono, err := parseFormat(header(tagFloat, 1, 32))
	if err != nil || mono.blockAlign != 4 {
		t.Errorf("mono float = %+v, %v; want 4-byte frames", mono, err)
	}

	ext := header(tagExtensible, 4, 32)
	binary.LittleEndian.PutUint16(ext[24:], tagFloat)
	quad, err := parseFormat(ext)
	if err != nil || quad.tag != tagFloat || quad.blockAlign != 16 {
		t.Errorf("extensible = %+v, %v; want float with 16-byte frames", quad, err)
	}

	for name, b := range map[string][]byte{
		"short":           make([]byte, 4),
		"short extension": header(tagExtensible, 2, 32)[:18],
		"8-bit":           header(tagPCM, 1, 8),
		"unknown tag":     header(99, 2, 16),
		"no channels":     header(tagFloat, 0, 32),
	} {
		if _, err := parseFormat(b); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestPeak(t *testing.T) {
	floats := func(vs ...float32) (b []byte) {
		for _, v := range vs {
			b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v))
		}
		return b
	}
	tests := []struct {
		name string
		f    format
		b    []byte
		want float64
	}{
		{"empty", format{tag: tagFloat, bits: 32}, nil, 0},
		{"float negative peak", format{tag: tagFloat, bits: 32}, floats(0.1, -0.75, 0.2), 0.75},
		{"float clips", format{tag: tagFloat, bits: 32}, floats(3), 1},
		{"float NaN skipped", format{tag: tagFloat, bits: 32}, floats(float32(math.NaN()), 0.5), 0.5},
		{"int16", format{tag: tagPCM, bits: 16}, []byte{0, 0x40, 0, 0x80}, 1},
		{"int24", format{tag: tagPCM, bits: 24}, []byte{0, 0, 0xC0}, 0.5},
		{"int32", format{tag: tagPCM, bits: 32}, []byte{0, 0, 0, 0x40}, 0.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f.peak(tt.b); math.Abs(got-tt.want) > 1e-6 {
				t.Errorf("peak = %v, want %v", got, tt.want)
			}
		})
	}
}
