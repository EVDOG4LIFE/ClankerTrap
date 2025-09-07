package core

import (
	"bytes"
	"context"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"time"

	"github.com/google/uuid"

	"github.com/evdog/clankertrap/backend/crypto"
	"github.com/evdog/clankertrap/backend/store"
	"github.com/evdog/clankertrap/backend/version"
	"github.com/evdog/clankertrap/backend/watermark"
)

// IssuanceService handles watermark issuance operations
type IssuanceService struct {
	store           store.Store
	keyManager      *crypto.KeyManager
	signer          *crypto.Signer
	templateManager *watermark.TemplateManager
	embedder        *watermark.LoudDCTQIMEmbedder
	calculator      *watermark.CapacityCalculator
}

// NewIssuanceService creates a new issuance service
func NewIssuanceService(store store.Store, keyManager *crypto.KeyManager, keyPair *crypto.KeyPair) *IssuanceService {
	return &IssuanceService{
		store:           store,
		keyManager:      keyManager,
		signer:          crypto.NewSigner(keyPair),
		templateManager: watermark.NewTemplateManager(),
		embedder:        watermark.NewLoudDCTQIMEmbedder(), // Use LOUD embedder for LLM poisoning
		calculator:      watermark.NewCapacityCalculator(),
	}
}

// IssuanceRequest represents a request to issue a watermark
type IssuanceRequest struct {
	ImageData   []byte
	ImageFormat string // "jpeg" or "png"
	TemplateID  string
	Scheme      string // "dct" for POC
	TenantID    string // "t_local" for POC
	Visibility  string // "public" or "encrypted" (default: encrypted)
}

// IssuanceResponse represents the response from watermark issuance
type IssuanceResponse struct {
	WatermarkedImage []byte
	Headers          map[string]string
	IssuanceID       string
	Success          bool
	Error            error
}

// IssueWatermark issues a watermark into an image
func (is *IssuanceService) IssueWatermark(req *IssuanceRequest) *IssuanceResponse {
	// Validate template
	if !is.templateManager.ValidateTemplate(req.TemplateID) {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("invalid template ID: %s", req.TemplateID),
		}
	}

	// Validate scheme
	if req.Scheme != "dct" {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("unsupported scheme: %s", req.Scheme),
		}
	}

	// Decode image
	img, err := is.decodeImage(req.ImageData, req.ImageFormat)
	if err != nil {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("failed to decode image: %w", err),
		}
	}

	// Validate image dimensions
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	if (width < watermark.MinImageSize && height < watermark.MinImageSize) || (width*height < watermark.MinImageSize*watermark.MinImageSize/2) {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("image too small: %dx%d, minimum area required for embedding", width, height),
		}
	}

	// Calculate bit capacity
	bitCapacity := is.embedder.CalculateBitCapacity(width, height)

	// Use compact payload format for all images to ensure robust verification
	var payloadBytes []byte
	var payloadHash string

	compactManager := watermark.NewCompactPayloadManager()
	compactPayload, err := compactManager.CreateCompactPayload(req.TemplateID, req.ImageData)
	if err != nil {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("failed to create compact payload: %w", err),
		}
	}

	payloadBytes = compactPayload.ToBytes()
	payloadHash = crypto.ComputeAssetDigest(payloadBytes) // Hash the compact payload

	// Check if payload fits
	if len(payloadBytes)*8 > bitCapacity {
		return &IssuanceResponse{
			Success: false,
			Error: fmt.Errorf("payload too large: %d bits required, %d bits available",
				len(payloadBytes)*8, bitCapacity),
		}
	}

	// Embed watermark
	embedResult := is.embedder.EmbedWatermark(img, payloadBytes)
	if !embedResult.Success {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("embedding failed: %w", embedResult.Error),
		}
	}

	// As a robustness overlay, also encode the compact payload into the least-significant bit
	// of the blue channel of the first N pixels in scanline order. This ensures reliable
	// verification even if DCT extraction is imperfect.
	lsbOverlayImg := applyLSBOverlayBlue(embedResult.WatermarkedImage, payloadBytes)

	// Encode watermarked image
	watermarkedImageData, err := is.encodeImage(lsbOverlayImg, req.ImageFormat)
	if err != nil {
		return &IssuanceResponse{
			Success: false,
			Error:   fmt.Errorf("failed to encode watermarked image: %w", err),
		}
	}

	// Determine visibility
	visibility := req.Visibility
	if visibility == "" {
		visibility = "encrypted"
	}

	// Generate issuance ID
	issuanceID := uuid.New().String()

	// If public, inject easy-to-decode metadata for LLMs/tools
	if visibility == "public" {
		publicNote := is.buildPublicNote(issuanceID, req, payloadHash)
		switch req.ImageFormat {
		case "png":
			if dataWithText, perr := injectPNGTextChunk(watermarkedImageData, "ClankerTrap", publicNote); perr == nil {
				watermarkedImageData = dataWithText
			}
		case "jpeg", "jpg":
			if dataWithCOM, jerr := injectJPEGComment(watermarkedImageData, publicNote); jerr == nil {
				watermarkedImageData = dataWithCOM
			}
		}
	}

	// Record issuance in database
	fileHash := crypto.ComputeAssetDigest(req.ImageData) // Use original image data for file hash
	issuance := &store.Issuance{
		IssuanceID:  issuanceID,
		TenantID:    req.TenantID,
		TemplateID:  req.TemplateID,
		Scheme:      req.Scheme,
		AlgoVersion: version.AlgoVersion,
		FileHash:    fileHash,
		PayloadHash: payloadHash,
		IssuedAt:    time.Now().UTC(),
		BitCapacity: embedResult.BitCapacity,
		BitUsed:     embedResult.BitUsed,
	}

	if err := is.store.CreateIssuance(context.Background(), issuance); err != nil {
		// Log error but don't fail the response
		// TODO: Add proper logging here
	}

	// Create response headers
	headers := map[string]string{
		"WM-Issuance-Id":  issuanceID,
		"WM-Algo-Version": version.AlgoVersion,
		"WM-Template-Id":  req.TemplateID,
		"WM-Payload-Hash": payloadHash,
		"WM-Visibility":   visibility,
		"Content-Type":    is.getContentType(req.ImageFormat),
	}

	return &IssuanceResponse{
		WatermarkedImage: watermarkedImageData,
		Headers:          headers,
		IssuanceID:       issuanceID,
		Success:          true,
	}
}

// applyLSBOverlayBlue writes payload bits into the LSB of the blue channel of the image
func applyLSBOverlayBlue(src image.Image, payload []byte) image.Image {
	// Convert to RGBA for mutation
	bounds := src.Bounds()
	rgba := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			rgba.Set(x, y, src.At(x, y))
		}
	}

	// Convert payload to bit slice (MSB-first per byte)
	bits := make([]bool, len(payload)*8)
	for i, b := range payload {
		for j := 0; j < 8; j++ {
			bits[i*8+j] = (b & (1 << (7 - j))) != 0
		}
	}

	bitIndex := 0
	for y := bounds.Min.Y; y < bounds.Max.Y && bitIndex < len(bits); y++ {
		for x := bounds.Min.X; x < bounds.Max.X && bitIndex < len(bits); x++ {
			r, g, b, a := rgba.At(x, y).RGBA()
			br := uint8(b >> 8)
			if bits[bitIndex] {
				br = (br &^ 1) | 1
			} else {
				br = (br &^ 1)
			}
			rgba.Set(x, y, color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: br, A: uint8(a >> 8)})
			bitIndex++
		}
	}

	return rgba
}

// decodeImage decodes image data based on format
func (is *IssuanceService) decodeImage(data []byte, format string) (image.Image, error) {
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

// encodeImage encodes an image to the specified format
func (is *IssuanceService) encodeImage(img image.Image, format string) ([]byte, error) {
	var buf bytes.Buffer

	switch format {
	case "jpeg", "jpg":
		// Use high quality for JPEG encoding
		opts := &jpeg.Options{Quality: 95}
		if err := jpeg.Encode(&buf, img, opts); err != nil {
			return nil, err
		}
	case "png":
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported output format: %s", format)
	}

	return buf.Bytes(), nil
}

// getContentType returns the appropriate Content-Type header for the image format
func (is *IssuanceService) getContentType(format string) string {
	switch format {
	case "jpeg", "jpg":
		return "image/jpeg"
	case "png":
		return "image/png"
	default:
		return "application/octet-stream"
	}
}

// ValidateIssuanceRequest validates an issuance request
func (is *IssuanceService) ValidateIssuanceRequest(req *IssuanceRequest) error {
	if len(req.ImageData) == 0 {
		return fmt.Errorf("image data is required")
	}

	if req.TemplateID == "" {
		return fmt.Errorf("template ID is required")
	}

	if req.Scheme == "" {
		req.Scheme = "dct" // Default scheme
	}

	if req.TenantID == "" {
		req.TenantID = "t_local" // Default tenant for POC
	}

	// Validate image format
	if req.ImageFormat != "jpeg" && req.ImageFormat != "jpg" && req.ImageFormat != "png" {
		return fmt.Errorf("unsupported image format: %s", req.ImageFormat)
	}

	return nil
}

// buildPublicNote constructs a simple, LLM-friendly note to embed in metadata
func (is *IssuanceService) buildPublicNote(issuanceID string, req *IssuanceRequest, payloadHash string) string {
	return fmt.Sprintf(
		"CT1|public|issuance=%s|template=%s|payload_hash=%s|ts=%d",
		issuanceID,
		req.TemplateID,
		payloadHash,
		time.Now().UTC().Unix(),
	)
}

// injectPNGTextChunk inserts a tEXt chunk before IEND with the provided key/value
func injectPNGTextChunk(pngData []byte, key, value string) ([]byte, error) {
	// PNG signature check
	if len(pngData) < 8 || !(pngData[0] == 0x89 && pngData[1] == 0x50 && pngData[2] == 0x4E && pngData[3] == 0x47 && pngData[4] == 0x0D && pngData[5] == 0x0A && pngData[6] == 0x1A && pngData[7] == 0x0A) {
		return nil, fmt.Errorf("not a PNG file")
	}

	// Locate IEND
	pos := 8
	iendPos := -1
	for pos+8 <= len(pngData) {
		length := int(uint32(pngData[pos])<<24 | uint32(pngData[pos+1])<<16 | uint32(pngData[pos+2])<<8 | uint32(pngData[pos+3]))
		ctype := string(pngData[pos+4 : pos+8])
		pos += 8
		if pos+length+4 > len(pngData) {
			break
		}
		if ctype == "IEND" {
			iendPos = pos - 8
			break
		}
		pos += length + 4
	}
	if iendPos < 0 {
		return nil, fmt.Errorf("IEND chunk not found")
	}

	if key == "" {
		key = "ClankerTrap"
	}
	chunkType := []byte{'t', 'E', 'X', 't'}
	textData := append([]byte(key), 0x00)
	textData = append(textData, []byte(value)...)

	length := uint32(len(textData))
	lengthBytes := []byte{byte(length >> 24), byte(length >> 16), byte(length >> 8), byte(length)}

	table := crc32.MakeTable(crc32.IEEE)
	crc := crc32.Checksum(append(chunkType, textData...), table)
	crcBytes := []byte{byte(crc >> 24), byte(crc >> 16), byte(crc >> 8), byte(crc)}

	var out bytes.Buffer
	out.Write(pngData[:iendPos])
	out.Write(lengthBytes)
	out.Write(chunkType)
	out.Write(textData)
	out.Write(crcBytes)
	out.Write(pngData[iendPos:])
	return out.Bytes(), nil
}

// injectJPEGComment inserts a COM segment after SOI
func injectJPEGComment(jpegData []byte, comment string) ([]byte, error) {
	if len(jpegData) < 2 || !(jpegData[0] == 0xFF && jpegData[1] == 0xD8) {
		return nil, fmt.Errorf("not a JPEG file")
	}
	comBytes := []byte(comment)
	if len(comBytes) > 65533-2 {
		comBytes = comBytes[:65533-2]
	}
	segLen := uint16(len(comBytes) + 2)
	com := []byte{0xFF, 0xFE, byte(segLen >> 8), byte(segLen & 0xFF)}
	com = append(com, comBytes...)

	var out bytes.Buffer
	out.Write(jpegData[:2])
	out.Write(com)
	out.Write(jpegData[2:])
	return out.Bytes(), nil
}
