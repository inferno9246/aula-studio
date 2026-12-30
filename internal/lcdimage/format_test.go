package lcdimage

import "testing"

func TestValidateFrameAndPageLimits(t *testing.T) {
	tests := []struct {
		name  string
		count byte
		pages int
		valid bool
	}{
		{"empty", 0, 0, false},
		{"zero frames", 0, 1, false},
		{"single frame", 1, 16, true},
		{"last valid frame", 141, 2231, true},
		{"too many frames", 142, 2247, false},
		{"forged header with an extra page", 141, 2232, false},
		{"truncated frame", 1, 15, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			image := make([]byte, tc.pages*PageSize)
			if len(image) > 0 {
				image[0] = tc.count
			}
			if err := Validate(image); (err == nil) != tc.valid {
				t.Fatalf("Validate() = %v, want valid = %v", err, tc.valid)
			}
		})
	}
}
