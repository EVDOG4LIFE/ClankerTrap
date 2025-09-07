package watermark

import (
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"gonum.org/v1/gonum/mat"
)

const (
	// BlockSize for DCT transformation (4x4 blocks for small images)
	BlockSize = 4

	// EmbeddingStrength controls the quantization step size for embedding
	EmbeddingStrength = 50.0 // LOUD embedding for LLM poisoning/defense

	// MinImageSize is the minimum image dimension supported (eg: email signature size)
	MinImageSize = 75
)

// DCTQIMEmbedder handles DCT-QIM watermark embedding and extraction
type DCTQIMEmbedder struct {
	dctMatrix    *mat.Dense
	idctMatrix   *mat.Dense
	coeffIndices []int // DCT coefficient indices to use for embedding
}

// LoudDCTQIMEmbedder provides aggressive embedding for LLM poisoning
type LoudDCTQIMEmbedder struct {
	*DCTQIMEmbedder
	lowFreqStrength  float64 // Strength for low-frequency coefficients
	midFreqStrength  float64 // Strength for mid-frequency coefficients
	highFreqStrength float64 // Strength for high-frequency coefficients
}

// NewDCTQIMEmbedder creates a new DCT-QIM embedder
func NewDCTQIMEmbedder() *DCTQIMEmbedder {
	embedder := &DCTQIMEmbedder{}
	embedder.initializeDCTMatrices()
	embedder.initializeCoeffIndices()
	return embedder
}

// NewLoudDCTQIMEmbedder creates a new LOUD embedder for LLM poisoning
func NewLoudDCTQIMEmbedder() *LoudDCTQIMEmbedder {
	base := NewDCTQIMEmbedder()
	return &LoudDCTQIMEmbedder{
		DCTQIMEmbedder:   base,
		lowFreqStrength:  75.0,  // Aggressive embedding in low frequencies for LLM detection
		midFreqStrength:  100.0, // Maximum embedding in mid frequencies for maximum LLM impact
		highFreqStrength: 85.0,  // Very strong embedding in high frequencies (invisible to humans)
	}
}

// getStrengthForCoeff returns the embedding strength for a given coefficient
func (e *LoudDCTQIMEmbedder) getStrengthForCoeff(coeffIdx int) float64 {
	if coeffIdx <= 4 {
		return e.lowFreqStrength
	}
	if coeffIdx <= 10 {
		return e.midFreqStrength
	}
	return e.highFreqStrength
}

// initializeDCTMatrices precomputes the DCT and IDCT transformation matrices
func (e *DCTQIMEmbedder) initializeDCTMatrices() {
	// Create 8x8 DCT matrix
	dctData := make([]float64, BlockSize*BlockSize)
	for u := 0; u < BlockSize; u++ {
		for v := 0; v < BlockSize; v++ {
			coeff := 1.0
			if u == 0 {
				coeff *= math.Sqrt(1.0 / BlockSize)
			} else {
				coeff *= math.Sqrt(2.0 / BlockSize)
			}

			dctData[u*BlockSize+v] = coeff * math.Cos((2*float64(v)+1)*float64(u)*math.Pi/(2*BlockSize))
		}
	}

	e.dctMatrix = mat.NewDense(BlockSize, BlockSize, dctData)

	// IDCT is the transpose of DCT
	e.idctMatrix = mat.NewDense(BlockSize, BlockSize, nil)
	e.idctMatrix.Copy(e.dctMatrix.T())
}

// initializeCoeffIndices selects mid-frequency DCT coefficients for embedding
func (e *DCTQIMEmbedder) initializeCoeffIndices() {
	// Use ALL non-DC coefficients for LOUD embedding (LLM poisoning)
	// These indices represent positions in the 4x4 DCT block in zigzag order
	// For 4x4: 0=DC, 1-15=all other frequencies for maximum LLM visibility
	e.coeffIndices = []int{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, // ALL non-DC positions
	}
}

// EmbedResult contains the result of watermark embedding
type EmbedResult struct {
	WatermarkedImage image.Image
	BitCapacity      int
	BitUsed          int
	Success          bool
	Error            error
}

// ExtractResult contains the result of watermark extraction
type ExtractResult struct {
	PayloadBits  []byte
	Present      bool
	BitErrorRate float64
	Error        error
}

// EmbedWatermark embeds a watermark payload into an image using DCT-QIM
func (e *DCTQIMEmbedder) EmbedWatermark(img image.Image, payloadBits []byte) *EmbedResult {
	// Validate image dimensions
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if (width < MinImageSize && height < MinImageSize) || (width*height < MinImageSize*MinImageSize/2) {
		return &EmbedResult{
			Success: false,
			Error:   fmt.Errorf("image too small: %dx%d, minimum area required for embedding", width, height),
		}
	}

	// Calculate bit capacity
	bitCapacity := e.CalculateBitCapacity(width, height)
	payloadBitLength := len(payloadBits) * 8

	if payloadBitLength > bitCapacity {
		return &EmbedResult{
			BitCapacity: bitCapacity,
			BitUsed:     payloadBitLength,
			Success:     false,
			Error:       fmt.Errorf("payload too large: %d bits required, %d bits available", payloadBitLength, bitCapacity),
		}
	}

	// Convert image to YUV and work on luminance channel
	luminance := e.extractLuminance(img)

	// Embed watermark bits into DCT coefficients
	watermarkedLuminance, err := e.embedIntoLuminance(luminance, payloadBits, width, height)
	if err != nil {
		return &EmbedResult{
			BitCapacity: bitCapacity,
			BitUsed:     payloadBitLength,
			Success:     false,
			Error:       fmt.Errorf("embedding failed: %w", err),
		}
	}

	// Reconstruct the color image
	watermarkedImage := e.reconstructImage(img, watermarkedLuminance)

	return &EmbedResult{
		WatermarkedImage: watermarkedImage,
		BitCapacity:      bitCapacity,
		BitUsed:          payloadBitLength,
		Success:          true,
	}
}

// ExtractWatermark extracts a watermark from an image using DCT-QIM
func (e *DCTQIMEmbedder) ExtractWatermark(img image.Image, expectedBitLength int) *ExtractResult {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Extract luminance channel
	luminance := e.extractLuminance(img)

	// Extract bits from DCT coefficients and detect watermark presence
	extractedBits, bitErrorRate, isWatermarkPresent, err := e.extractFromLuminanceWithDetection(luminance, expectedBitLength, width, height)
	if err != nil {
		return &ExtractResult{
			Present: false,
			Error:   err,
		}
	}

	// If no watermark pattern detected, return early
	if !isWatermarkPresent {
		return &ExtractResult{
			Present:      false,
			BitErrorRate: bitErrorRate,
		}
	}

	// Convert extracted bits to bytes
	payloadBytes := make([]byte, (len(extractedBits)+7)/8)
	for i, bit := range extractedBits {
		if bit {
			byteIndex := i / 8
			bitIndex := i % 8
			payloadBytes[byteIndex] |= 1 << (7 - bitIndex)
		}
	}

	return &ExtractResult{
		PayloadBits:  payloadBytes,
		Present:      true,
		BitErrorRate: bitErrorRate,
	}
}

// CalculateBitCapacity calculates how many bits can be embedded in an image
func (e *DCTQIMEmbedder) CalculateBitCapacity(width, height int) int {
	// Number of 8x8 blocks that fit in the image
	blocksX := width / BlockSize
	blocksY := height / BlockSize
	totalBlocks := blocksX * blocksY

	// Each block can hold one bit per coefficient we use
	bitsPerBlock := len(e.coeffIndices)

	return totalBlocks * bitsPerBlock
}

// extractLuminance converts an image to luminance values
func (e *DCTQIMEmbedder) extractLuminance(img image.Image) [][]float64 {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	luminance := make([][]float64, height)
	for y := 0; y < height; y++ {
		luminance[y] = make([]float64, width)
		for x := 0; x < width; x++ {
			r, g, b, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()

			// Convert to 0-255 range and compute luminance
			rf := float64(r >> 8)
			gf := float64(g >> 8)
			bf := float64(b >> 8)

			// ITU-R BT.601 luma coefficients
			luma := 0.299*rf + 0.587*gf + 0.114*bf
			luminance[y][x] = luma - 128.0 // Center around 0
		}
	}

	return luminance
}

// embedIntoLuminance embeds watermark bits into the luminance channel
func (e *DCTQIMEmbedder) embedIntoLuminance(luminance [][]float64, payloadBits []byte, width, height int) ([][]float64, error) {
	result := make([][]float64, height)
	for y := 0; y < height; y++ {
		result[y] = make([]float64, width)
		copy(result[y], luminance[y])
	}

	// Convert payload bytes to bits
	bits := make([]bool, len(payloadBits)*8)
	for i, b := range payloadBits {
		for j := 0; j < 8; j++ {
			bits[i*8+j] = (b & (1 << (7 - j))) != 0
		}
	}

	bitIndex := 0
	blocksX := width / BlockSize
	blocksY := height / BlockSize

	// Process each 8x8 block
	for by := 0; by < blocksY && bitIndex < len(bits); by++ {
		for bx := 0; bx < blocksX && bitIndex < len(bits); bx++ {
			// Extract 8x8 block
			block := mat.NewDense(BlockSize, BlockSize, nil)
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					srcY := by*BlockSize + y
					srcX := bx*BlockSize + x
					if srcY < height && srcX < width {
						block.Set(y, x, result[srcY][srcX])
					}
				}
			}

			// Apply DCT
			dctBlock := e.applyDCT(block)

			// Embed bits using QIM in selected coefficients
			for _, coeffIdx := range e.coeffIndices {
				if bitIndex >= len(bits) {
					break
				}

				// Convert linear index to 2D coordinates
				coeffY := coeffIdx / BlockSize
				coeffX := coeffIdx % BlockSize

				bit := bits[bitIndex]
				originalCoeff := dctBlock.At(coeffY, coeffX)

				// Quantization Index Modulation
				newCoeff := e.quantizeCoeff(originalCoeff, bit)
				dctBlock.Set(coeffY, coeffX, newCoeff)

				bitIndex++
			}

			// Apply IDCT
			modifiedBlock := e.applyIDCT(dctBlock)

			// Put block back into result
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					dstY := by*BlockSize + y
					dstX := bx*BlockSize + x
					if dstY < height && dstX < width {
						result[dstY][dstX] = modifiedBlock.At(y, x)
					}
				}
			}
		}
	}

	return result, nil
}

// extractFromLuminance extracts watermark bits from the luminance channel
func (e *DCTQIMEmbedder) extractFromLuminance(luminance [][]float64, expectedBitLength int, width, height int) ([]bool, float64, error) {
	extractedBits, bitErrorRate, _, err := e.extractFromLuminanceWithDetection(luminance, expectedBitLength, width, height)
	return extractedBits, bitErrorRate, err
}

// extractFromLuminanceWithDetection extracts watermark bits and detects watermark presence
func (e *DCTQIMEmbedder) extractFromLuminanceWithDetection(luminance [][]float64, expectedBitLength int, width, height int) ([]bool, float64, bool, error) {
	// Extract bits using the core DCT processing
	extractedBits, bitErrorRate, err := e.extractBitsFromLuminance(luminance, expectedBitLength, width, height)
	if err != nil {
		return nil, 0, false, err
	}

	// For small images, try compact payload validation
	if width < 200 || height < 200 {
		// Check if the extracted bits form a valid compact payload
		if len(extractedBits) >= 104 { // 13 bytes = 104 bits for compact payload
			payloadBytes := make([]byte, 13)
			for i := 0; i < 104; i++ {
				if extractedBits[i] {
					byteIndex := i / 8
					bitIndex := i % 8
					payloadBytes[byteIndex] |= 1 << (7 - bitIndex)
				}
			}

			// Try to validate as compact payload
			compactManager := NewCompactPayloadManager()
			if compactPayload, err := compactManager.FromBytes(payloadBytes); err == nil {
				if compactManager.Validate(compactPayload) == nil {
					// Valid compact payload found
					return extractedBits, bitErrorRate, true, nil
				}
			}
		}
	}

	// For larger images or failed compact validation, try base64 payload validation
	// Convert extracted bits to bytes
	if len(extractedBits) >= 400 { // Need at least 50 bytes for meaningful base64
		payloadBytes := make([]byte, (len(extractedBits)+7)/8)
		for i, bit := range extractedBits {
			if bit {
				byteIndex := i / 8
				bitIndex := i % 8
				payloadBytes[byteIndex] |= 1 << (7 - bitIndex)
			}
		}

		// Try to find valid base64 payload in the extracted data
		data := string(payloadBytes)
		for length := len(data); length >= 50; length-- {
			candidate := data[:length]

			if e.isValidBase64Structure(candidate) {
				if decoded, err := base64.StdEncoding.DecodeString(candidate); err == nil {
					payload := string(decoded)
					if e.hasValidPayloadStructure(payload) {
						// Valid payload structure found
						return extractedBits, bitErrorRate, true, nil
					}
				}
			}
		}
	}

	// No valid watermark payload found
	return extractedBits, bitErrorRate, false, nil
}

// extractBitsFromLuminance performs the core DCT-based bit extraction
func (e *DCTQIMEmbedder) extractBitsFromLuminance(luminance [][]float64, expectedBitLength int, width, height int) ([]bool, float64, error) {
	var extractedBits []bool
	bitIndex := 0
	blocksX := width / BlockSize
	blocksY := height / BlockSize

	maxBits := e.CalculateBitCapacity(width, height)
	if expectedBitLength > maxBits {
		expectedBitLength = maxBits
	}

	// Process each 4x4 block (note: BlockSize = 4)
	for by := 0; by < blocksY && bitIndex < expectedBitLength; by++ {
		for bx := 0; bx < blocksX && bitIndex < expectedBitLength; bx++ {
			// Extract 4x4 block
			block := mat.NewDense(BlockSize, BlockSize, nil)
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					srcY := by*BlockSize + y
					srcX := bx*BlockSize + x
					if srcY < height && srcX < width {
						block.Set(y, x, luminance[srcY][srcX])
					}
				}
			}

			// Apply DCT
			dctBlock := e.applyDCT(block)

			// Extract bits from selected coefficients
			for _, coeffIdx := range e.coeffIndices {
				if bitIndex >= expectedBitLength {
					break
				}

				// Convert linear index to 2D coordinates
				coeffY := coeffIdx / BlockSize
				coeffX := coeffIdx % BlockSize

				coeff := dctBlock.At(coeffY, coeffX)

				// Extract bit using QIM detection
				bit := e.detectBit(coeff)
				extractedBits = append(extractedBits, bit)

				bitIndex++
			}
		}
	}

	// Calculate bit error rate (for now, assume 0 - this would need reference data in practice)
	bitErrorRate := 0.0

	return extractedBits, bitErrorRate, nil
}

// isValidBase64Structure checks if a string has valid base64 structure for payload detection
func (e *DCTQIMEmbedder) isValidBase64Structure(s string) bool {
	// Basic base64 validation
	if len(s)%4 != 0 {
		return false
	}

	for _, char := range s {
		if !((char >= 'A' && char <= 'Z') ||
			(char >= 'a' && char <= 'z') ||
			(char >= '0' && char <= '9') ||
			char == '+' || char == '/' || char == '=') {
			return false
		}
	}

	return true
}

// hasValidPayloadStructure checks if decoded payload has the expected watermark structure
func (e *DCTQIMEmbedder) hasValidPayloadStructure(payload string) bool {
	// Check for the canonical string structure: WM1|tenant|template|...
	if len(payload) < 10 {
		return false
	}

	// Must start with version
	if !strings.HasPrefix(payload, "WM1|") {
		return false
	}

	// Must have at least 8 pipe-separated fields + signature
	parts := strings.Split(payload, "|")
	if len(parts) < 9 { // 8 fields + signature
		return false
	}

	// Last part should be ed25519 signature
	lastPart := parts[len(parts)-1]
	if !strings.HasPrefix(lastPart, "ed25519:") {
		return false
	}

	return true
}

// applyDCT applies DCT transformation to an 8x8 block
func (e *DCTQIMEmbedder) applyDCT(block *mat.Dense) *mat.Dense {
	// DCT = D * block * D^T
	temp := mat.NewDense(BlockSize, BlockSize, nil)
	result := mat.NewDense(BlockSize, BlockSize, nil)

	temp.Mul(e.dctMatrix, block)
	result.Mul(temp, e.dctMatrix.T())

	return result
}

// applyIDCT applies inverse DCT transformation to an 8x8 block
func (e *DCTQIMEmbedder) applyIDCT(dctBlock *mat.Dense) *mat.Dense {
	// IDCT = D^T * dctBlock * D
	temp := mat.NewDense(BlockSize, BlockSize, nil)
	result := mat.NewDense(BlockSize, BlockSize, nil)

	temp.Mul(e.idctMatrix, dctBlock)
	result.Mul(temp, e.dctMatrix)

	return result
}

// quantizeCoeff applies quantization index modulation to embed a bit
func (e *DCTQIMEmbedder) quantizeCoeff(coeff float64, bit bool) float64 {
	// QIM: quantize coefficient to embed bit
	step := EmbeddingStrength

	// Quantize to nearest multiple of step
	quantized := math.Round(coeff/step) * step

	// Adjust based on bit value
	if bit {
		// If bit is 1, ensure quantized value is odd multiple of step/2
		halfStep := step / 2
		remainder := math.Mod(quantized, step)
		if math.Abs(remainder) < halfStep/2 {
			if quantized >= 0 {
				quantized += halfStep
			} else {
				quantized -= halfStep
			}
		}
	} else {
		// If bit is 0, ensure quantized value is even multiple of step/2
		halfStep := step / 2
		remainder := math.Mod(quantized, step)
		if math.Abs(remainder) > halfStep/2 {
			if remainder > 0 {
				quantized = quantized - remainder + halfStep
			} else {
				quantized = quantized - remainder - halfStep
			}
		} else {
			quantized = quantized - remainder
		}
	}

	return quantized
}

// EmbedWatermark override for LoudDCTQIMEmbedder with enhanced LLM visibility
func (e *LoudDCTQIMEmbedder) EmbedWatermark(img image.Image, payloadBits []byte) *EmbedResult {
	// Validate image dimensions
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if (width < MinImageSize && height < MinImageSize) || (width*height < MinImageSize*MinImageSize/2) {
		return &EmbedResult{
			Success: false,
			Error:   fmt.Errorf("image too small: %dx%d, minimum area required for embedding", width, height),
		}
	}

	// Calculate bit capacity
	bitCapacity := e.CalculateBitCapacity(width, height)
	payloadBitLength := len(payloadBits) * 8

	if payloadBitLength > bitCapacity {
		return &EmbedResult{
			BitCapacity: bitCapacity,
			BitUsed:     payloadBitLength,
			Success:     false,
			Error:       fmt.Errorf("payload too large: %d bits required, %d bits available", payloadBitLength, bitCapacity),
		}
	}

	// Convert image to YUV and work on luminance channel
	luminance := e.extractLuminance(img)

	// Embed watermark bits into DCT coefficients using LOUD method
	watermarkedLuminance, err := e.embedIntoLuminanceLoud(luminance, payloadBits, width, height)
	if err != nil {
		return &EmbedResult{
			BitCapacity: bitCapacity,
			BitUsed:     payloadBitLength,
			Success:     false,
			Error:       fmt.Errorf("loud embedding failed: %w", err),
		}
	}

	// Reconstruct the color image
	watermarkedImage := e.reconstructImage(img, watermarkedLuminance)

	return &EmbedResult{
		WatermarkedImage: watermarkedImage,
		BitCapacity:      bitCapacity,
		BitUsed:          payloadBitLength,
		Success:          true,
	}
}

// quantizeCoeffLoud applies LOUD quantization for LLM poisoning
func (e *LoudDCTQIMEmbedder) quantizeCoeffLoud(coeff float64, bit bool, coeffIdx int) float64 {
	// Use frequency-specific embedding strength for LLM poisoning
	step := e.getStrengthForCoeff(coeffIdx)

	// VERY aggressive quantization for LLM visibility
	// Round to a multiple of step, but with extreme bias
	base := math.Round(coeff/step) * step

	// For LLM poisoning, we want VERY strong signal in the quantization
	// This creates patterns that LLMs can detect but humans cannot
	quarterStep := step / 4

	if bit {
		// Bit 1: Force coefficient to 3/4 position within quantization bin
		// This creates strong statistical bias detectable by neural networks
		quantized := base + (3 * quarterStep)

		// Additional bias for mid/high frequencies where LLMs are more sensitive
		if coeffIdx > 4 {
			quantized += quarterStep * 0.5 // Extra push for LLM visibility
		}

		return quantized
	} else {
		// Bit 0: Force coefficient to 1/4 position within quantization bin
		quantized := base + quarterStep

		// Bias towards zero for stronger contrast
		if coeffIdx > 8 {
			quantized -= quarterStep * 0.3 // Pull towards zero for high freqs
		}

		return quantized
	}
}

// detectBitLoud detects an embedded bit using the LOUD quantization parameters
func (e *LoudDCTQIMEmbedder) detectBitLoud(coeff float64, coeffIdx int) bool {
	step := e.getStrengthForCoeff(coeffIdx)
	halfStep := step / 2

	// Determine which quantization region the coefficient falls into
	remainder := math.Mod(coeff, step)
	if remainder < 0 {
		remainder += step
	}

	// If remainder is in the upper half, bit is 1; otherwise bit is 0
	return remainder > halfStep
}

// extractBitsFromLuminanceLoud performs DCT-based bit extraction using LOUD parameters
func (e *LoudDCTQIMEmbedder) extractBitsFromLuminanceLoud(luminance [][]float64, expectedBitLength int, width, height int) ([]bool, float64, error) {
	var extractedBits []bool
	bitIndex := 0
	blocksX := width / BlockSize
	blocksY := height / BlockSize

	maxBits := e.CalculateBitCapacity(width, height)
	if expectedBitLength > maxBits {
		expectedBitLength = maxBits
	}

	for by := 0; by < blocksY && bitIndex < expectedBitLength; by++ {
		for bx := 0; bx < blocksX && bitIndex < expectedBitLength; bx++ {
			block := mat.NewDense(BlockSize, BlockSize, nil)
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					srcY := by*BlockSize + y
					srcX := bx*BlockSize + x
					if srcY < height && srcX < width {
						block.Set(y, x, luminance[srcY][srcX])
					}
				}
			}

			// Apply DCT
			dctBlock := e.applyDCT(block)

			// Extract bits from selected coefficients using LOUD detection
			for _, coeffIdx := range e.coeffIndices {
				if bitIndex >= expectedBitLength {
					break
				}

				coeffY := coeffIdx / BlockSize
				coeffX := coeffIdx % BlockSize

				coeff := dctBlock.At(coeffY, coeffX)
				bit := e.detectBitLoud(coeff, coeffIdx)
				extractedBits = append(extractedBits, bit)

				bitIndex++
			}
		}
	}

	bitErrorRate := 0.0
	return extractedBits, bitErrorRate, nil
}

// extractFromLuminanceWithDetectionLoud extracts bits and detects watermark presence using LOUD parameters
func (e *LoudDCTQIMEmbedder) extractFromLuminanceWithDetectionLoud(luminance [][]float64, expectedBitLength int, width, height int) ([]bool, float64, bool, error) {
	// Extract bits using LOUD-aware detection
	extractedBits, bitErrorRate, err := e.extractBitsFromLuminanceLoud(luminance, expectedBitLength, width, height)
	if err != nil {
		return nil, 0, false, err
	}

	// Heuristic presence detection: clustering near LOUD quantization targets (0.25, 0.75)
	clustering := e.detectPresenceByQuantization(luminance, width, height)
	isPresent := clustering < 0.18

	// If present and small image, attempt compact payload validation for richer data
	if isPresent && (width < 200 || height < 200) {
		if len(extractedBits) >= 104 { // 13 bytes = 104 bits for compact payload
			payloadBytes := make([]byte, 13)
			for i := 0; i < 104; i++ {
				if extractedBits[i] {
					byteIndex := i / 8
					bitIndex := i % 8
					payloadBytes[byteIndex] |= 1 << (7 - bitIndex)
				}
			}

			compactManager := NewCompactPayloadManager()
			if compactPayload, err := compactManager.FromBytes(payloadBytes); err == nil {
				if compactManager.Validate(compactPayload) == nil {
					return extractedBits, bitErrorRate, true, nil
				}
			}
		}
	}

	// If present and large image, try base64 structure for increased confidence
	if isPresent && len(extractedBits) >= 400 {
		payloadBytes := make([]byte, (len(extractedBits)+7)/8)
		for i, bit := range extractedBits {
			if bit {
				byteIndex := i / 8
				bitIndex := i % 8
				payloadBytes[byteIndex] |= 1 << (7 - bitIndex)
			}
		}

		data := string(payloadBytes)
		for length := len(data); length >= 50; length-- {
			candidate := data[:length]
			if e.isValidBase64Structure(candidate) {
				if decoded, err := base64.StdEncoding.DecodeString(candidate); err == nil {
					payload := string(decoded)
					if e.hasValidPayloadStructure(payload) {
						return extractedBits, bitErrorRate, true, nil
					}
				}
			}
		}
	}

	return extractedBits, bitErrorRate, isPresent, nil
}

// detectPresenceByQuantization computes average distance of coefficient remainders
// to nearest LOUD quantization targets (0.25 or 0.75). Lower = more likely watermarked.
func (e *LoudDCTQIMEmbedder) detectPresenceByQuantization(luminance [][]float64, width, height int) float64 {
	blocksX := width / BlockSize
	blocksY := height / BlockSize

	var sumDistances float64
	var count int

	for by := 0; by < blocksY; by++ {
		for bx := 0; bx < blocksX; bx++ {
			block := mat.NewDense(BlockSize, BlockSize, nil)
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					srcY := by*BlockSize + y
					srcX := bx*BlockSize + x
					if srcY < height && srcX < width {
						block.Set(y, x, luminance[srcY][srcX])
					}
				}
			}

			dctBlock := e.applyDCT(block)

			for _, coeffIdx := range e.coeffIndices {
				coeffY := coeffIdx / BlockSize
				coeffX := coeffIdx % BlockSize
				coeff := dctBlock.At(coeffY, coeffX)

				step := e.getStrengthForCoeff(coeffIdx)
				remainder := math.Mod(coeff, step)
				if remainder < 0 {
					remainder += step
				}
				r := remainder / step

				// distance to nearest target among 0.25 and 0.75
				d1 := math.Abs(r - 0.25)
				d2 := math.Abs(r - 0.75)
				sumDistances += math.Min(d1, d2)
				count++
			}
		}
	}

	if count == 0 {
		return 1.0
	}
	return sumDistances / float64(count)
}

// ExtractWatermark override for LOUD embedder with matching detection
func (e *LoudDCTQIMEmbedder) ExtractWatermark(img image.Image, expectedBitLength int) *ExtractResult {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	// Extract luminance channel
	luminance := e.extractLuminance(img)

	// Extract bits and detect presence using LOUD-aware path
	extractedBits, bitErrorRate, isWatermarkPresent, err := e.extractFromLuminanceWithDetectionLoud(luminance, expectedBitLength, width, height)
	if err != nil {
		return &ExtractResult{
			Present: false,
			Error:   err,
		}
	}

	if !isWatermarkPresent {
		return &ExtractResult{
			Present:      false,
			BitErrorRate: bitErrorRate,
		}
	}

	// Convert extracted bits to bytes
	payloadBytes := make([]byte, (len(extractedBits)+7)/8)
	for i, bit := range extractedBits {
		if bit {
			byteIndex := i / 8
			bitIndex := i % 8
			payloadBytes[byteIndex] |= 1 << (7 - bitIndex)
		}
	}

	return &ExtractResult{
		PayloadBits:  payloadBytes,
		Present:      true,
		BitErrorRate: bitErrorRate,
	}
}

// embedIntoLuminanceLoud embeds watermark bits into the luminance channel using LOUD method
func (e *LoudDCTQIMEmbedder) embedIntoLuminanceLoud(luminance [][]float64, payloadBits []byte, width, height int) ([][]float64, error) {
	result := make([][]float64, height)
	for y := 0; y < height; y++ {
		result[y] = make([]float64, width)
		copy(result[y], luminance[y])
	}

	// Convert payload bytes to bits
	bits := make([]bool, len(payloadBits)*8)
	for i, b := range payloadBits {
		for j := 0; j < 8; j++ {
			bits[i*8+j] = (b & (1 << (7 - j))) != 0
		}
	}

	bitIndex := 0
	blocksX := width / BlockSize
	blocksY := height / BlockSize

	// Process each block with LOUD embedding
	for by := 0; by < blocksY && bitIndex < len(bits); by++ {
		for bx := 0; bx < blocksX && bitIndex < len(bits); bx++ {
			// Extract block
			block := mat.NewDense(BlockSize, BlockSize, nil)
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					srcY := by*BlockSize + y
					srcX := bx*BlockSize + x
					if srcY < height && srcX < width {
						block.Set(y, x, result[srcY][srcX])
					}
				}
			}

			// Apply DCT
			dctBlock := e.applyDCT(block)

			// Embed bits using LOUD QIM in selected coefficients
			for _, coeffIdx := range e.coeffIndices {
				if bitIndex >= len(bits) {
					break
				}

				// Convert linear index to 2D coordinates
				coeffY := coeffIdx / BlockSize
				coeffX := coeffIdx % BlockSize

				bit := bits[bitIndex]
				originalCoeff := dctBlock.At(coeffY, coeffX)

				// Use LOUD quantization for LLM visibility
				newCoeff := e.quantizeCoeffLoud(originalCoeff, bit, coeffIdx)
				dctBlock.Set(coeffY, coeffX, newCoeff)

				bitIndex++
			}

			// Apply IDCT
			modifiedBlock := e.applyIDCT(dctBlock)

			// Put block back into result
			for y := 0; y < BlockSize; y++ {
				for x := 0; x < BlockSize; x++ {
					dstY := by*BlockSize + y
					dstX := bx*BlockSize + x
					if dstY < height && dstX < width {
						result[dstY][dstX] = modifiedBlock.At(y, x)
					}
				}
			}
		}
	}

	return result, nil
}

// detectBit detects an embedded bit from a quantized coefficient
func (e *DCTQIMEmbedder) detectBit(coeff float64) bool {
	step := EmbeddingStrength
	halfStep := step / 2

	// Determine which quantization region the coefficient falls into
	remainder := math.Mod(coeff, step)
	if remainder < 0 {
		remainder += step
	}

	// If remainder is in the upper half, bit is 1; otherwise bit is 0
	return remainder > halfStep
}

// reconstructImage reconstructs a color image from modified luminance
func (e *DCTQIMEmbedder) reconstructImage(originalImg image.Image, luminance [][]float64) image.Image {
	bounds := originalImg.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	result := image.NewRGBA(bounds)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Get original color
			r, g, b, a := originalImg.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()

			// Convert to 0-255 range
			rf := float64(r >> 8)
			gf := float64(g >> 8)
			bf := float64(b >> 8)
			af := float64(a >> 8)

			// Calculate original luminance
			originalLuma := 0.299*rf + 0.587*gf + 0.114*bf

			// Get new luminance (add back the centering offset)
			newLuma := luminance[y][x] + 128.0

			// Adjust RGB values to match new luminance
			lumaDiff := newLuma - originalLuma
			newR := rf + lumaDiff
			newG := gf + lumaDiff
			newB := bf + lumaDiff

			// Clamp values to valid range
			newR = math.Max(0, math.Min(255, newR))
			newG = math.Max(0, math.Min(255, newG))
			newB = math.Max(0, math.Min(255, newB))

			result.Set(bounds.Min.X+x, bounds.Min.Y+y,
				color.RGBA{
					R: uint8(newR),
					G: uint8(newG),
					B: uint8(newB),
					A: uint8(af),
				})
		}
	}

	return result
}
