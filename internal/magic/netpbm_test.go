package magic

import "testing"

func TestNetpbmHeaderWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		detector Detector
		input    string
		expected bool
	}{
		{"pbm LF", NetPBM, "P1\n2 2\n0 1\n1 0\n", true},
		{"pbm CRLF", NetPBM, "P1\r\n2 2\r\n0 1\r\n1 0\r\n", true},
		{"pgm header on one line", NetPGM, "P2 2 1 255\n0 255\n", true},
		{"pgm tab after magic", NetPGM, "P2\t2 1\n255\n0 255\n", true},
		{"ppm CRLF", NetPPM, "P3\r\n# comment\r\n2 1\r\n255\r\n255 0 0 0 255 0\r\n", true},
		{"ppm header on one line", NetPPM, "P3 2 1 255\n255 0 0 0 255 0\n", true},
		{"no whitespace after magic", NetPPM, "P32 1 255\n", false},
		{"no size", NetPPM, "P3 \n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.detector([]byte(tt.input), 0); got != tt.expected {
				t.Errorf("got %v, want %v", got, tt.expected)
			}
		})
	}
}
