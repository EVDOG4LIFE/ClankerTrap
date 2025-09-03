package api

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

// SupportedMediaType represents supported image media types
type SupportedMediaType string

const (
	MediaTypeJPEG SupportedMediaType = "image/jpeg"
	MediaTypePNG  SupportedMediaType = "image/png"
)

// ValidationConfig contains validation configuration
type ValidationConfig struct {
	MaxFileBytes   int64
	MaxDimension   int
	MinDimension   int
	SupportedTypes []SupportedMediaType
}

// NewValidationConfig creates a new validation configuration
func NewValidationConfig(maxFileMB, maxDimPx int) *ValidationConfig {
	return &ValidationConfig{
		MaxFileBytes: int64(maxFileMB) * 1024 * 1024,
		MaxDimension: maxDimPx,
		MinDimension: 512, // Minimum size for watermarking
		SupportedTypes: []SupportedMediaType{
			MediaTypeJPEG,
			MediaTypePNG,
		},
	}
}

// FileValidationResult contains the result of file validation
type FileValidationResult struct {
	MediaType  string
	Size       int64
	Dimensions ImageDimensions
	Data       []byte
	IsValid    bool
	Errors     []*AppError
}

// ImageDimensions represents image width and height
type ImageDimensions struct {
	Width  int
	Height int
}

// Validator handles input validation
type Validator struct {
	config *ValidationConfig
}

// NewValidator creates a new input validator
func NewValidator(config *ValidationConfig) *Validator {
	return &Validator{
		config: config,
	}
}

// ValidateFile validates an uploaded file from multipart form
func (v *Validator) ValidateFile(fileHeader *multipart.FileHeader) (*FileValidationResult, error) {
	result := &FileValidationResult{
		Errors: make([]*AppError, 0),
	}

	// Check file size
	if fileHeader.Size > v.config.MaxFileBytes {
		result.Errors = append(result.Errors, PayloadTooLargeError(v.config.MaxFileBytes))
		return result, nil
	}

	// Open the file
	file, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer file.Close()

	// Read all data
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file data: %w", err)
	}

	result.Data = data
	result.Size = int64(len(data))

	// Validate media type
	mediaType, appErr := v.validateMediaType(fileHeader.Filename, data)
	if appErr != nil {
		result.Errors = append(result.Errors, appErr)
		return result, nil
	}
	result.MediaType = mediaType

	// Validate image dimensions
	dimensions, appErr := v.validateImageDimensions(data)
	if appErr != nil {
		result.Errors = append(result.Errors, appErr)
		return result, nil
	}
	result.Dimensions = *dimensions

	// Check if valid
	result.IsValid = len(result.Errors) == 0

	return result, nil
}

// validateMediaType validates the media type of the file
func (v *Validator) validateMediaType(filename string, data []byte) (string, *AppError) {
	// Detect media type from content
	mediaType := http.DetectContentType(data)

	// Parse media type to remove parameters
	baseMediaType, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		return "", InvalidInputError("file", "unable to determine media type")
	}

	// Check if it's a supported type
	supported := false
	for _, supportedType := range v.config.SupportedTypes {
		if baseMediaType == string(supportedType) {
			supported = true
			break
		}
	}

	if !supported {
		return "", UnsupportedMediaError(baseMediaType)
	}

	// Additional check for animated formats (GIF detection)
	if baseMediaType == "image/gif" {
		return "", UnsupportedMediaError("animated formats not supported")
	}

	// Validate file extension matches content type
	ext := strings.ToLower(filepath.Ext(filename))
	expectedExt := getExpectedExtension(baseMediaType)
	if expectedExt != "" && ext != expectedExt {
		return "", InvalidInputError("file",
			fmt.Sprintf("file extension %s does not match content type %s", ext, baseMediaType))
	}

	return baseMediaType, nil
}

// validateImageDimensions validates image dimensions
func (v *Validator) validateImageDimensions(data []byte) (*ImageDimensions, *AppError) {
	// Decode image to get dimensions
	img, _, err := image.DecodeConfig(strings.NewReader(string(data)))
	if err != nil {
		return nil, InvalidInputError("file", "invalid image format")
	}

	dimensions := &ImageDimensions{
		Width:  img.Width,
		Height: img.Height,
	}

	// Check minimum dimensions
	if img.Width < v.config.MinDimension || img.Height < v.config.MinDimension {
		return dimensions, ImageTooSmallError(img.Width, img.Height, v.config.MinDimension)
	}

	// Check maximum dimensions
	if img.Width > v.config.MaxDimension || img.Height > v.config.MaxDimension {
		return dimensions, InvalidInputError("image",
			fmt.Sprintf("image dimensions %dx%d exceed maximum %dx%d",
				img.Width, img.Height, v.config.MaxDimension, v.config.MaxDimension))
	}

	return dimensions, nil
}

// ValidateTemplateID validates a template ID
func (v *Validator) ValidateTemplateID(templateID string) *AppError {
	if templateID == "" {
		return InvalidInputError("template_id", "cannot be empty")
	}

	if len(templateID) > 64 {
		return InvalidInputError("template_id", "cannot exceed 64 characters")
	}

	// Check for valid characters (alphanumeric, underscore, dash)
	for _, char := range templateID {
		if !isValidTemplateIDChar(char) {
			return InvalidInputError("template_id", "contains invalid characters (only alphanumeric, underscore, and dash allowed)")
		}
	}

	return nil
}

// ValidateScheme validates a watermarking scheme
func (v *Validator) ValidateScheme(scheme string) *AppError {
	if scheme == "" {
		// Default to DCT if not provided
		return nil
	}

	supportedSchemes := []string{"dct"}
	for _, supported := range supportedSchemes {
		if scheme == supported {
			return nil
		}
	}

	return InvalidInputError("scheme", fmt.Sprintf("unsupported scheme '%s', supported: %v", scheme, supportedSchemes))
}

// ValidateIdempotencyKey validates an idempotency key
func (v *Validator) ValidateIdempotencyKey(key string) *AppError {
	if key == "" {
		return InvalidInputError("idempotency_key", "cannot be empty")
	}

	if len(key) > 255 {
		return InvalidInputError("idempotency_key", "cannot exceed 255 characters")
	}

	return nil
}

// getExpectedExtension returns the expected file extension for a media type
func getExpectedExtension(mediaType string) string {
	switch mediaType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	default:
		return ""
	}
}

// isValidTemplateIDChar checks if a character is valid for template IDs
func isValidTemplateIDChar(char rune) bool {
	return (char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z') ||
		(char >= '0' && char <= '9') ||
		char == '_' || char == '-'
}

// ValidateRequestBody validates common request fields
func (v *Validator) ValidateRequestBody(templateID, scheme, idempotencyKey string) []*AppError {
	var errors []*AppError

	if err := v.ValidateTemplateID(templateID); err != nil {
		errors = append(errors, err)
	}

	if err := v.ValidateScheme(scheme); err != nil {
		errors = append(errors, err)
	}

	if idempotencyKey != "" {
		if err := v.ValidateIdempotencyKey(idempotencyKey); err != nil {
			errors = append(errors, err)
		}
	}

	return errors
}

// IsAnimatedGIF checks if the data represents an animated GIF
func IsAnimatedGIF(data []byte) bool {
	// Simple check for animated GIF by looking for multiple image blocks
	if len(data) < 6 || string(data[:6]) != "GIF87a" && string(data[:6]) != "GIF89a" {
		return false
	}

	// Look for multiple image separators (0x21 0xF9) which indicate animation
	separatorCount := 0
	for i := 0; i < len(data)-1; i++ {
		if data[i] == 0x21 && data[i+1] == 0xF9 {
			separatorCount++
			if separatorCount > 1 {
				return true
			}
		}
	}

	return false
}
