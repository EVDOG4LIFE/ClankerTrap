package unit

import (
	"image"
	"image/color"
	"testing"

	"github.com/evdog/clankertrap/backend/watermark"
)

func TestSmallImageSupport(t *testing.T) {
	testCases := []struct {
		name   string
		width  int
		height int
	}{
		{"Email signature 75x75", 75, 75},
		{"Small logo 80x60", 80, 60},
		{"Tiny square 100x100", 100, 100},
		{"Profile pic 150x150", 150, 150},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Create test image
			img := createSmallTestImage(tc.width, tc.height)

			// Test capacity calculation
			calc := watermark.NewCapacityCalculator()
			capacity, err := calc.CalculateCapacity(img)
			if err != nil {
				t.Errorf("Failed to calculate capacity for %dx%d: %v", tc.width, tc.height, err)
				return
			}

			t.Logf("Image %dx%d has capacity: %d bits", tc.width, tc.height, capacity)

			// Test compact payload creation
			compactManager := watermark.NewCompactPayloadManager()
			requiredBits := compactManager.GetPayloadSizeBits()

			if capacity < requiredBits {
				t.Errorf("Insufficient capacity: image has %d bits, compact payload requires %d bits",
					capacity, requiredBits)
				return
			}

			// Test compact payload workflow
			testCompactPayload(t, compactManager, img, tc.width, tc.height)
		})
	}
}

func testCompactPayload(t *testing.T, compactManager *watermark.CompactPayloadManager, img image.Image, width, height int) {
	// Create compact payload
	originalData := []byte("test image data")
	compactPayload, err := compactManager.CreateCompactPayload("uwu", originalData)
	if err != nil {
		t.Errorf("Failed to create compact payload: %v", err)
		return
	}

	// Test serialization
	payloadBytes := compactPayload.ToBytes()
	if len(payloadBytes) != 13 {
		t.Errorf("Expected 13 bytes, got %d", len(payloadBytes))
		return
	}

	// Test deserialization
	deserializedPayload, err := compactManager.FromBytes(payloadBytes)
	if err != nil {
		t.Errorf("Failed to deserialize compact payload: %v", err)
		return
	}

	// Test validation
	err = compactManager.Validate(deserializedPayload)
	if err != nil {
		t.Errorf("Compact payload validation failed: %v", err)
		return
	}

	// Test template ID retrieval
	templateID, err := compactManager.GetTemplateID(deserializedPayload)
	if err != nil {
		t.Errorf("Failed to get template ID: %v", err)
		return
	}

	if templateID != "uwu" {
		t.Errorf("Expected template ID 'uwu', got '%s'", templateID)
	}

	t.Logf("Compact payload test passed for %dx%d image", width, height)
}

func TestDCTQIMWithSmallBlocks(t *testing.T) {
	embedder := watermark.NewDCTQIMEmbedder()

	// Test with 75x75 image
	img := createSmallTestImage(75, 75)
	capacity := embedder.CalculateBitCapacity(75, 75)

	t.Logf("75x75 image capacity: %d bits", capacity)

	// Create a small test payload (compact format)
	compactManager := watermark.NewCompactPayloadManager()
	compactPayload, err := compactManager.CreateCompactPayload("uwu", []byte("test"))
	if err != nil {
		t.Fatalf("Failed to create compact payload: %v", err)
	}

	payloadBytes := compactPayload.ToBytes()
	t.Logf("Compact payload size: %d bytes (%d bits)", len(payloadBytes), len(payloadBytes)*8)

	// Test embedding
	embedResult := embedder.EmbedWatermark(img, payloadBytes)
	if !embedResult.Success {
		t.Fatalf("Embedding failed: %v", embedResult.Error)
	}

	t.Logf("Embedding successful: %d/%d bits used", embedResult.BitUsed, embedResult.BitCapacity)

	// Test extraction
	extractResult := embedder.ExtractWatermark(embedResult.WatermarkedImage, len(payloadBytes)*8)
	if extractResult.Error != nil {
		t.Fatalf("Extraction failed: %v", extractResult.Error)
	}

	if !extractResult.Present {
		t.Fatal("Watermark should be present after embedding")
	}

	t.Logf("Extraction successful with BER: %f", extractResult.BitErrorRate)

	// Compare extracted payload
	if len(extractResult.PayloadBits) != len(payloadBytes) {
		t.Errorf("Payload length mismatch: expected %d, got %d",
			len(payloadBytes), len(extractResult.PayloadBits))
		return
	}

	// Count bit differences
	differences := 0
	for i := 0; i < len(payloadBytes); i++ {
		if extractResult.PayloadBits[i] != payloadBytes[i] {
			differences++
		}
	}

	errorRate := float64(differences) / float64(len(payloadBytes))
	t.Logf("Byte error rate: %f (%d/%d bytes differ)", errorRate, differences, len(payloadBytes))

	if errorRate > 0.2 { // Allow up to 20% byte errors for small images
		t.Errorf("Error rate too high: %f", errorRate)
	}
}

func createSmallTestImage(width, height int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Create a detailed pattern for small images
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Create a more complex pattern with gradients and details
			r := uint8((x * 255) / width)
			g := uint8((y * 255) / height)
			b := uint8(((x + y) * 255) / (width + height))

			// Add some texture
			noise := uint8((x*y + x + y) % 64)
			r = uint8((int(r) + int(noise)) / 2)
			g = uint8((int(g) + int(noise)) / 2)
			b = uint8((int(b) + int(noise)) / 2)

			img.Set(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}

	return img
}

func TestCompactPayloadValidation(t *testing.T) {
	compactManager := watermark.NewCompactPayloadManager()

	// Test all template IDs
	templateIDs := []string{"uwu", "backwards", "base64", "silent"}

	for _, templateID := range templateIDs {
		t.Run(templateID, func(t *testing.T) {
			payload, err := compactManager.CreateCompactPayload(templateID, []byte("test"))
			if err != nil {
				t.Errorf("Failed to create payload for template %s: %v", templateID, err)
				return
			}

			err = compactManager.Validate(payload)
			if err != nil {
				t.Errorf("Validation failed for template %s: %v", templateID, err)
				return
			}

			retrievedID, err := compactManager.GetTemplateID(payload)
			if err != nil {
				t.Errorf("Failed to retrieve template ID: %v", err)
				return
			}

			if retrievedID != templateID {
				t.Errorf("Template ID mismatch: expected %s, got %s", templateID, retrievedID)
			}
		})
	}
}
