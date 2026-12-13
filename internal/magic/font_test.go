package magic

import (
	"bytes"
	"testing"
)

// otfHeader builds an OpenType table directory with sfntVersion OTTO
// followed by one 16 byte table record for each tag.
func otfHeader(tags ...string) []byte {
	b := []byte("OTTO\x00")
	b = append(b, byte(len(tags)))
	b = append(b, make([]byte, 6)...) // searchRange, entrySelector, rangeShift
	for _, tag := range tags {
		b = append(b, tag...)
		b = append(b, make([]byte, 12)...) // checksum, offset, length
	}
	return append(b, bytes.Repeat([]byte{0}, 16)...)
}

func TestOtf(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		expected bool
	}{
		{"CFF", otfHeader("CFF ", "GPOS", "GSUB", "OS/2"), true},
		{"BASE then CFF", otfHeader("BASE", "CFF ", "GPOS"), true},
		{"CFF2", otfHeader("CFF2", "GPOS", "GSUB", "OS/2"), true},
		{"BASE then CFF2", otfHeader("BASE", "CFF2", "GDEF", "GPOS"), true},
		{"no CFF table", otfHeader("cmap", "head", "hhea", "hmtx"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Otf(tt.input, 0); got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
