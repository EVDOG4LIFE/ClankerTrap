package watermark

import (
	"fmt"
	"image"
)

// CapacityCalculator provides bit capacity estimation for watermark embedding
type CapacityCalculator struct {
	embedder *DCTQIMEmbedder
}

// NewCapacityCalculator creates a new capacity calculator
func NewCapacityCalculator() *CapacityCalculator {
	return &CapacityCalculator{
		embedder: NewDCTQIMEmbedder(),
	}
}

// CalculateCapacity calculates the bit capacity for a given image
func (cc *CapacityCalculator) CalculateCapacity(img image.Image) (int, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Validate minimum dimensions - both dimensions should be at least MinImageSize
	// or the total area should be sufficient for embedding
	if (width < MinImageSize && height < MinImageSize) || (width*height < MinImageSize*MinImageSize/2) {
		return 0, fmt.Errorf("image too small: %dx%d, minimum area required for embedding",
			width, height)
	}

	capacity := cc.embedder.CalculateBitCapacity(width, height)

	// For very small images, ensure we have at least enough capacity for compact payload
	compactManager := NewCompactPayloadManager()
	minRequired := compactManager.GetPayloadSizeBits()

	if capacity < minRequired {
		return 0, fmt.Errorf("insufficient capacity: image supports %d bits, compact payload requires %d bits",
			capacity, minRequired)
	}

	return capacity, nil
}

// ValidatePayloadSize checks if a payload can fit in the given image
func (cc *CapacityCalculator) ValidatePayloadSize(img image.Image, payloadSizeBytes int) error {
	capacity, err := cc.CalculateCapacity(img)
	if err != nil {
		return err
	}

	requiredBits := payloadSizeBytes * 8
	if requiredBits > capacity {
		return fmt.Errorf("payload too large: requires %d bits, image capacity is %d bits",
			requiredBits, capacity)
	}

	return nil
}

// GetCapacityInfo returns detailed capacity information for an image
func (cc *CapacityCalculator) GetCapacityInfo(img image.Image) (*CapacityInfo, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if width < MinImageSize || height < MinImageSize {
		return nil, fmt.Errorf("image too small: %dx%d, minimum required: %dx%d",
			width, height, MinImageSize, MinImageSize)
	}

	capacity := cc.embedder.CalculateBitCapacity(width, height)

	// Calculate block statistics
	blocksX := width / BlockSize
	blocksY := height / BlockSize
	totalBlocks := blocksX * blocksY
	bitsPerBlock := len(cc.embedder.coeffIndices)

	return &CapacityInfo{
		TotalBits:    capacity,
		TotalBytes:   capacity / 8,
		TotalBlocks:  totalBlocks,
		BitsPerBlock: bitsPerBlock,
		ImageWidth:   width,
		ImageHeight:  height,
		BlocksX:      blocksX,
		BlocksY:      blocksY,
	}, nil
}

// CapacityInfo contains detailed information about watermark capacity
type CapacityInfo struct {
	TotalBits    int `json:"total_bits"`
	TotalBytes   int `json:"total_bytes"`
	TotalBlocks  int `json:"total_blocks"`
	BitsPerBlock int `json:"bits_per_block"`
	ImageWidth   int `json:"image_width"`
	ImageHeight  int `json:"image_height"`
	BlocksX      int `json:"blocks_x"`
	BlocksY      int `json:"blocks_y"`
}
