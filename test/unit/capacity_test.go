package unit

import (
	"image"
	"image/color"
	"testing"

	"github.com/evdog/clankertrap/backend/watermark"
)

func TestCapacityCalculator(t *testing.T) {
	calc := watermark.NewCapacityCalculator()

	// Create test images of different sizes
	testCases := []struct {
		name        string
		width       int
		height      int
		expectError bool
		minCapacity int
	}{
		{"Small valid image", 512, 512, false, 1000},
		{"Large image", 1920, 1080, false, 10000},
		{"Square HD image", 1024, 1024, false, 5000},
		{"Too small area", 50, 50, true, 0},
		{"Very tiny", 30, 30, true, 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create test image
			img := createTestImage(tc.width, tc.height)

			// Test capacity calculation
			capacity, err := calc.CalculateCapacity(img)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error for image size %dx%d", tc.width, tc.height)
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if capacity < tc.minCapacity {
				t.Errorf("Expected capacity >= %d, got %d", tc.minCapacity, capacity)
			}

			// Test capacity info
			info, err := calc.GetCapacityInfo(img)
			if err != nil {
				t.Errorf("Failed to get capacity info: %v", err)
				return
			}

			if info.TotalBits != capacity {
				t.Errorf("Capacity info mismatch: expected %d, got %d", capacity, info.TotalBits)
			}

			if info.TotalBytes != capacity/8 {
				t.Errorf("Bytes calculation wrong: expected %d, got %d", capacity/8, info.TotalBytes)
			}

			if info.ImageWidth != tc.width {
				t.Errorf("Wrong image width in info: expected %d, got %d", tc.width, info.ImageWidth)
			}

			if info.ImageHeight != tc.height {
				t.Errorf("Wrong image height in info: expected %d, got %d", tc.height, info.ImageHeight)
			}
		})
	}
}

func TestPayloadValidation(t *testing.T) {
	calc := watermark.NewCapacityCalculator()

	// Create a test image
	img := createTestImage(1024, 1024)

	testCases := []struct {
		name             string
		payloadSizeBytes int
		expectError      bool
	}{
		{"Small payload", 100, false},
		{"Medium payload", 500, false},
		{"Large but valid payload", 1000, false},
		{"Too large payload", 50000, true}, // Way too large for 1024x1024
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := calc.ValidatePayloadSize(img, tc.payloadSizeBytes)

			if tc.expectError && err == nil {
				t.Errorf("Expected error for payload size %d bytes", tc.payloadSizeBytes)
			}

			if !tc.expectError && err != nil {
				t.Errorf("Unexpected error for payload size %d bytes: %v", tc.payloadSizeBytes, err)
			}
		})
	}
}

// createTestImage creates a simple test image of the specified dimensions
func createTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with a simple pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Create a simple checkerboard pattern
			if (x+y)%2 == 0 {
				img.Set(x, y, color.RGBA{R: 100, G: 150, B: 200, A: 255})
			} else {
				img.Set(x, y, color.RGBA{R: 200, G: 150, B: 100, A: 255})
			}
		}
	}

	return img
}
