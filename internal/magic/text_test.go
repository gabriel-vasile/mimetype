package magic

import (
	"strings"
	"testing"
)

// Benchmark JSON inputs that can cause slow-downs.
func BenchmarkJSONPathological(b *testing.B) {
	const n = 1000
	hugeArray := []byte(
		strings.Repeat("[1,", n) +
			`2,3,"abc",true,false,null` +
			strings.Repeat("]", n))
	hugeObject := []byte(
		strings.Repeat(`{"a": 1, "b":`, n) +
			`{"c":[2,3,"abc",true,false,null]}` +
			strings.Repeat("}", n))

	b.ReportAllocs()
	for b.Loop() {
		if !JSON(hugeArray, 0) {
			b.Fatal("huge array should be JSON")
		}
		if !JSON(hugeObject, 0) {
			b.Fatal("huge object should be JSON")
		}
		GeoJSON(hugeArray, 0)
		GeoJSON(hugeObject, 0)
		HAR(hugeArray, 0)
		HAR(hugeObject, 0)
		GLTF(hugeArray, 0)
		GLTF(hugeObject, 0)
		NdJSON(hugeArray, 0)
		NdJSON(hugeObject, 0)
	}
}

func TestRFC822(t *testing.T) {
	testcases := []struct {
		name     string
		in       string
		expected bool
	}{{
		"empty", "", false,
	}, {
		"one hint", "Cc: cc@mail.com", false,
	}, {
		"two identical hints", "Cc: cc@mail.com\nCc: cc@mail.com", true,
	}, {
		"two different hints", "Cc: cc@mail.com\nTo: to@mail.com", true,
	}, {
		"junk at start", "junk\nCc: cc@mail.com\nTo: to@mail.com", false,
	}, {
		"junk later", "Cc: cc@mail.com\njunk To: to@mail.com", false,
	}}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := RFC822([]byte(tc.in), 0)
			if tc.expected != got {
				t.Errorf("expected: %t, got: %t", tc.expected, got)
			}
		})
	}
}

func TestJSONWithUTF8BOMAndReadLimit(t *testing.T) {
	const bom = "\xEF\xBB\xBF"
	doc := bom + `{"a":[1,2,3,4,5,6,7,8,9]}`
	// The input was cut by the read limit, so a missing closing brace is fine.
	cut := doc[:len(doc)-1]
	if !JSON([]byte(cut), uint32(len(cut))) {
		t.Errorf("truncated JSON with a UTF-8 BOM should be detected as JSON")
	}
	if !JSON([]byte(doc), uint32(len(doc)+1)) {
		t.Errorf("complete JSON with a UTF-8 BOM should be detected as JSON")
	}
	if JSON([]byte(cut), uint32(len(cut)+1)) {
		t.Errorf("incomplete JSON that was not cut by the read limit should not be detected as JSON")
	}
}
