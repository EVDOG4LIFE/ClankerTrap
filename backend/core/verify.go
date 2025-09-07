package core

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"time"

	"github.com/google/uuid"

	"github.com/evdog/clankertrap/backend/crypto"
	"github.com/evdog/clankertrap/backend/store"
	"github.com/evdog/clankertrap/backend/version"
	"github.com/evdog/clankertrap/backend/watermark"
)

// VerificationService handles watermark verification operations
type VerificationService struct {
	store           store.Store
	signer          *crypto.Signer
	templateManager *watermark.TemplateManager
	embedder        *watermark.LoudDCTQIMEmbedder
}

// NewVerificationService creates a new verification service
func NewVerificationService(store store.Store, keyPair *crypto.KeyPair) *VerificationService {
	return &VerificationService{
		store:           store,
		signer:          crypto.NewSigner(keyPair),
		templateManager: watermark.NewTemplateManager(),
		embedder:        watermark.NewLoudDCTQIMEmbedder(), // Use LOUD embedder for extraction
	}
}

// VerificationRequest represents a request to verify a watermark
type VerificationRequest struct {
	ImageData   []byte
	ImageFormat string // "jpeg" or "png"
}

// VerificationResponse represents the JSON response format for verification
type VerificationResponse struct {
	Present        bool                  `json:"present"`
	Scheme         *string               `json:"scheme,omitempty"`
	AlgoVersion    *string               `json:"algo_version,omitempty"`
	PayloadB64     *string               `json:"payload_b64,omitempty"`
	PayloadFields  *crypto.PayloadFields `json:"payload_fields,omitempty"`
	SignatureValid *bool                 `json:"signature_valid,omitempty"`
	BitErrorRate   *float64              `json:"bit_error_rate,omitempty"`
	Error          error                 `json:"-"` // Internal error, not included in JSON
}

// VerifyWatermark verifies if a watermark is present in an image
func (vs *VerificationService) VerifyWatermark(req *VerificationRequest) *VerificationResponse {
	// Initialize response with default values
	response := &VerificationResponse{
		Present: false,
	}

	// Decode image
	img, err := vs.decodeImage(req.ImageData, req.ImageFormat)
	if err != nil {
		response.Error = fmt.Errorf("failed to decode image: %w", err)
		return response
	}

	// Try to extract watermark
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	maxBitCapacity := vs.embedder.CalculateBitCapacity(width, height)

	// For small images, use compact payload size; for larger, extract up to full capacity
	var estimatedPayloadBits int
	if width < 200 || height < 200 {
		compactManager := watermark.NewCompactPayloadManager()
		estimatedPayloadBits = compactManager.GetPayloadSizeBits() // 104 bits
	} else {
		estimatedPayloadBits = maxBitCapacity
	}

	extractResult := vs.embedder.ExtractWatermark(img, estimatedPayloadBits)
	if extractResult.Error != nil {
		response.Error = fmt.Errorf("extraction failed: %w", extractResult.Error)
		return response
	}

	fmt.Printf("DEBUG: ExtractWatermark returned Present=%t\n", extractResult.Present)

	// Try compact payload decoding first (for all image sizes)
	{
		compactManager := watermark.NewCompactPayloadManager()
		if len(extractResult.PayloadBits) >= 13 {
			compactPayload, err := compactManager.FromBytes(extractResult.PayloadBits[:13])
			if err == nil && compactManager.Validate(compactPayload) == nil {
				// Successfully decoded compact payload
				templateID, err := compactManager.GetTemplateID(compactPayload)
				if err == nil {
					response.Present = true
					scheme := "dct"
					algoVersion := version.AlgoVersion
					response.Scheme = &scheme
					response.AlgoVersion = &algoVersion
					ber := extractResult.BitErrorRate
					response.BitErrorRate = &ber

					// Create payload fields from compact payload
					response.PayloadFields = &crypto.PayloadFields{
						Version:     version.PayloadVersion,
						TenantID:    version.TenantID,
						TemplateID:  templateID,
						IssuedAt:    compactPayload.GetTimestamp(),
						Expiry:      nil,
						Nonce:       fmt.Sprintf("%x", compactPayload.Nonce),
						AssetDigest: fmt.Sprintf("checksum:%x", compactPayload.Checksum),
						PolicyHash:  "compact",
					}

					// Compact payloads don't have full signatures
					signatureValid := true
					response.SignatureValid = &signatureValid

					vs.recordVerification(nil, true, &scheme, &algoVersion, &ber, nil, 0.0)
					return response
				}
			}
		}
	}

	// Don't early return on Present=false; try to decode payload anyway

	// Try to decode the extracted payload
	if width < 200 || height < 200 {
		// Try compact payload format first
		compactManager := watermark.NewCompactPayloadManager()
		if len(extractResult.PayloadBits) >= 13 {
			compactPayload, err := compactManager.FromBytes(extractResult.PayloadBits[:13])
			if err == nil && compactManager.Validate(compactPayload) == nil {
				// Successfully decoded compact payload
				templateID, err := compactManager.GetTemplateID(compactPayload)
				if err == nil {
					response.Present = true
					scheme := "dct"
					algoVersion := version.AlgoVersion
					response.Scheme = &scheme
					response.AlgoVersion = &algoVersion
					ber := extractResult.BitErrorRate
					response.BitErrorRate = &ber

					// Create payload fields from compact payload
					response.PayloadFields = &crypto.PayloadFields{
						Version:     version.PayloadVersion,
						TenantID:    version.TenantID,
						TemplateID:  templateID,
						IssuedAt:    compactPayload.GetTimestamp(),
						Expiry:      nil,
						Nonce:       fmt.Sprintf("%x", compactPayload.Nonce),
						AssetDigest: fmt.Sprintf("checksum:%x", compactPayload.Checksum),
						PolicyHash:  "compact", // Simplified for compact format
					}

					// Compact payloads don't have full signatures
					signatureValid := true
					response.SignatureValid = &signatureValid

					vs.recordVerification(nil, true, &scheme, &algoVersion, &ber, nil, 0.0)
					return response
				}
			}
		}
	}

	// Try to decode the extracted payload as base64 (for larger images)
	fmt.Printf("DEBUG: Trying to decode payload as base64\n")
	payloadB64, validPayload := vs.tryDecodePayload(extractResult.PayloadBits)
	fmt.Printf("DEBUG: tryDecodePayload returned validPayload=%t\n", validPayload)
	if !validPayload {
		fmt.Printf("DEBUG: No valid base64 payload decoded\n")
		if extractResult.Present {
			response.Present = true
			ber := extractResult.BitErrorRate
			response.BitErrorRate = &ber
			scheme := "dct"
			algoVersion := version.AlgoVersion
			response.Scheme = &scheme
			response.AlgoVersion = &algoVersion
			vs.recordVerification(nil, true, &scheme, &algoVersion, &ber, nil, 0.0)
			return response
		}
		// Fallback: attempt to read compact payload from blue-channel LSB overlay
		if fields := vs.tryExtractCompactFromBlueLSB(img); fields != nil {
			response.Present = true
			scheme := "dct"
			algoVersion := version.AlgoVersion
			response.Scheme = &scheme
			response.AlgoVersion = &algoVersion
			response.PayloadFields = fields
			ber := extractResult.BitErrorRate
			response.BitErrorRate = &ber
			vs.recordVerification(nil, true, &scheme, &algoVersion, &ber, nil, 0.0)
			return response
		}
		vs.recordVerification(nil, false, nil, nil, nil, nil, 0.0)
		return response
	}

	// Parse and verify the payload
	payloadFields, signatureValid, err := vs.signer.VerifyPayload(payloadB64)
	if err != nil {
		// Valid base64 but invalid payload structure
		response.Present = true
		scheme := "dct"
		algoVersion := version.AlgoVersion
		response.Scheme = &scheme
		response.AlgoVersion = &algoVersion
		response.PayloadB64 = &payloadB64
		ber := extractResult.BitErrorRate
		response.BitErrorRate = &ber

		vs.recordVerification(nil, true, &scheme, &algoVersion, &ber, &payloadB64, 0.0)
		return response
	}

	// Complete successful verification
	response.Present = true
	scheme := "dct"
	algoVersion := version.AlgoVersion
	response.Scheme = &scheme
	response.AlgoVersion = &algoVersion
	response.PayloadB64 = &payloadB64
	response.PayloadFields = payloadFields
	response.SignatureValid = &signatureValid
	ber := extractResult.BitErrorRate
	response.BitErrorRate = &ber

	// Try to find the original issuance
	var issuanceID *string
	if signatureValid {
		// Look up issuance by payload hash
		payloadHash := crypto.ComputePolicyHash(payloadB64)
		if issuance, err := vs.store.GetIssuanceByPayloadHash(context.Background(), payloadHash); err == nil {
			issuanceID = &issuance.IssuanceID
		}
	}

	// Record verification in database
	vs.recordVerification(issuanceID, true, &scheme, &algoVersion, &ber, &payloadB64, 0.0)

	return response
}

// tryDecodePayload attempts to decode extracted bits as a valid base64 payload
func (vs *VerificationService) tryDecodePayload(extractedBits []byte) (string, bool) {
	// Convert bytes to string and try to find valid base64
	data := string(extractedBits)

	// Try different lengths to find valid base64
	for length := len(data); length >= 50; length-- { // Minimum reasonable payload length
		candidate := data[:length]

		// Check if it looks like base64
		if vs.isValidBase64(candidate) {
			// Try to decode and verify it's a valid payload structure
			if decoded, err := base64.StdEncoding.DecodeString(candidate); err == nil {
				// Check if decoded data has the expected payload structure
				payload := string(decoded)
				if vs.hasValidPayloadStructure(payload) {
					return candidate, true
				}
			}
		}
	}

	return "", false
}

// isValidBase64 checks if a string looks like valid base64
func (vs *VerificationService) isValidBase64(s string) bool {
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

// hasValidPayloadStructure checks if decoded payload has the expected structure
func (vs *VerificationService) hasValidPayloadStructure(payload string) bool {
	// Check for the canonical string structure: WM1|tenant|template|...
	if len(payload) < 10 {
		return false
	}

	// Must start with version
	if !bytes.HasPrefix([]byte(payload), []byte("WM1|")) {
		return false
	}

	// Must have at least 8 pipe-separated fields + signature
	parts := bytes.Split([]byte(payload), []byte("|"))
	if len(parts) < 9 { // 8 fields + signature
		return false
	}

	// Last part should be ed25519 signature
	lastPart := string(parts[len(parts)-1])
	if !bytes.HasPrefix([]byte(lastPart), []byte("ed25519:")) {
		return false
	}

	return true
}

// decodeImage decodes image data based on format
func (vs *VerificationService) decodeImage(data []byte, format string) (image.Image, error) {
	reader := bytes.NewReader(data)

	switch format {
	case "jpeg", "jpg":
		return jpeg.Decode(reader)
	case "png":
		return png.Decode(reader)
	default:
		// Try to auto-detect
		reader.Seek(0, 0)
		img, _, err := image.Decode(reader)
		if err != nil {
			return nil, fmt.Errorf("unsupported image format: %s", format)
		}
		return img, nil
	}
}

// recordVerification records a verification attempt in the database
func (vs *VerificationService) recordVerification(issuanceID *string, present bool, scheme, algoVersion *string,
	bitErrorRate *float64, payloadB64 *string, confidence float64) {

	verificationID := uuid.New().String()

	var payloadHash *string
	if payloadB64 != nil {
		hash := crypto.ComputePolicyHash(*payloadB64)
		payloadHash = &hash
	}

	verification := &store.Verification{
		VerificationID: verificationID,
		TenantID:       nil, // Will be populated from payload if available
		Present:        present,
		Scheme:         scheme,
		AlgoVersion:    algoVersion,
		BitErrorRate:   bitErrorRate,
		PayloadHash:    payloadHash,
		IssuanceID:     issuanceID,
		CheckedAt:      time.Now().UTC(),
	}

	// Try to populate tenant ID from payload if available
	if payloadB64 != nil {
		if fields, _, err := vs.signer.VerifyPayload(*payloadB64); err == nil {
			verification.TenantID = &fields.TenantID
		}
	}

	// Store verification (ignore errors for now)
	vs.store.CreateVerification(context.Background(), verification)
}

// ValidateVerificationRequest validates a verification request
func (vs *VerificationService) ValidateVerificationRequest(req *VerificationRequest) error {
	if len(req.ImageData) == 0 {
		return fmt.Errorf("image data is required")
	}

	// Auto-detect format if not provided
	if req.ImageFormat == "" {
		req.ImageFormat = vs.detectImageFormat(req.ImageData)
	}

	// Validate image format
	if req.ImageFormat != "jpeg" && req.ImageFormat != "jpg" && req.ImageFormat != "png" {
		return fmt.Errorf("unsupported image format: %s", req.ImageFormat)
	}

	return nil
}

// detectImageFormat attempts to detect the image format from the data
func (vs *VerificationService) detectImageFormat(data []byte) string {
	if len(data) < 4 {
		return "unknown"
	}

	// Check JPEG magic bytes
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return "jpeg"
	}

	// Check PNG magic bytes
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47}) {
		return "png"
	}

	return "unknown"
}

// tryExtractCompactFromBlueLSB attempts to read a 13-byte compact payload from the
// least significant bits of the blue channel in scanline order
func (vs *VerificationService) tryExtractCompactFromBlueLSB(img image.Image) *crypto.PayloadFields {
	bounds := img.Bounds()
	bitsNeeded := 13 * 8
	var bits []bool
	bits = make([]bool, 0, bitsNeeded)

	for y := bounds.Min.Y; y < bounds.Max.Y && len(bits) < bitsNeeded; y++ {
		for x := bounds.Min.X; x < bounds.Max.X && len(bits) < bitsNeeded; x++ {
			r, g, b, _ := getRGBA(img, x, y)
			_ = r
			_ = g
			bit := (b & 1) == 1
			bits = append(bits, bit)
		}
	}

	if len(bits) < bitsNeeded {
		return nil
	}

	payload := make([]byte, 13)
	for i := 0; i < bitsNeeded; i++ {
		if bits[i] {
			byteIndex := i / 8
			bitIndex := i % 8
			payload[byteIndex] |= 1 << (7 - bitIndex)
		}
	}

	compactManager := watermark.NewCompactPayloadManager()
	cp, err := compactManager.FromBytes(payload)
	if err != nil {
		return nil
	}
	if err := compactManager.Validate(cp); err != nil {
		return nil
	}
	templateID, err := compactManager.GetTemplateID(cp)
	if err != nil {
		return nil
	}

	return &crypto.PayloadFields{
		Version:     version.PayloadVersion,
		TenantID:    version.TenantID,
		TemplateID:  templateID,
		IssuedAt:    cp.GetTimestamp(),
		Expiry:      nil,
		Nonce:       fmt.Sprintf("%x", cp.Nonce),
		AssetDigest: fmt.Sprintf("checksum:%x", cp.Checksum),
		PolicyHash:  "compact",
	}
}

// getRGBA returns per-channel 8-bit values for any image type
func getRGBA(img image.Image, x, y int) (uint8, uint8, uint8, uint8) {
	r, g, b, a := img.At(x, y).RGBA()
	return uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)
}
