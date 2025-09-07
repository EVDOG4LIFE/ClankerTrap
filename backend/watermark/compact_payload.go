package watermark

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"time"

	"github.com/evdog/clankertrap/backend/crypto"
)

// CompactPayload represents a minimal payload for small images
type CompactPayload struct {
	TemplateID uint8   // 1 byte: 0=uwu, 1=backwards, 2=base64, 3=silent
	Timestamp  uint32  // 4 bytes: Unix timestamp (good until 2106)
	Nonce      [4]byte // 4 bytes: shortened nonce
	Checksum   [4]byte // 4 bytes: CRC32 of original data
}

// CompactPayloadManager handles compact payloads for small images
type CompactPayloadManager struct {
	templateMapping map[string]uint8
	reverseMapping  map[uint8]string
}

// NewCompactPayloadManager creates a new compact payload manager
func NewCompactPayloadManager() *CompactPayloadManager {
	templateMapping := map[string]uint8{
		"uwu":       0,
		"backwards": 1,
		"base64":    2,
		"silent":    3,
	}

	reverseMapping := make(map[uint8]string)
	for k, v := range templateMapping {
		reverseMapping[v] = k
	}

	return &CompactPayloadManager{
		templateMapping: templateMapping,
		reverseMapping:  reverseMapping,
	}
}

// CreateCompactPayload creates a compact payload from the full payload
func (cpm *CompactPayloadManager) CreateCompactPayload(templateID string, originalData []byte) (*CompactPayload, error) {
	// Map template ID to number
	templateNum, exists := cpm.templateMapping[templateID]
	if !exists {
		return nil, fmt.Errorf("unknown template ID: %s", templateID)
	}

	// Create compact payload
	payload := &CompactPayload{
		TemplateID: templateNum,
		Timestamp:  uint32(time.Now().Unix()),
	}

	// Generate short nonce
	nonce, err := crypto.GenerateNonce()
	if err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Use first 4 bytes of the hex-decoded nonce
	nonceBytes := []byte(nonce)
	if len(nonceBytes) >= 8 { // hex string, so 8 chars = 4 bytes
		for i := 0; i < 4 && i*2+1 < len(nonceBytes); i++ {
			high := hexToByte(nonceBytes[i*2])
			low := hexToByte(nonceBytes[i*2+1])
			payload.Nonce[i] = (high << 4) | low
		}
	}

	// Calculate checksum of original data
	hash := sha256.Sum256(originalData)
	copy(payload.Checksum[:], hash[:4]) // Use first 4 bytes of SHA256

	return payload, nil
}

// ToBytes converts compact payload to byte array (13 bytes total)
func (cp *CompactPayload) ToBytes() []byte {
	result := make([]byte, 13)

	result[0] = cp.TemplateID
	binary.BigEndian.PutUint32(result[1:5], cp.Timestamp)
	copy(result[5:9], cp.Nonce[:])
	copy(result[9:13], cp.Checksum[:])

	return result
}

// FromBytes creates a compact payload from bytes
func (cpm *CompactPayloadManager) FromBytes(data []byte) (*CompactPayload, error) {
	if len(data) != 13 {
		return nil, fmt.Errorf("invalid compact payload length: expected 13, got %d", len(data))
	}

	payload := &CompactPayload{
		TemplateID: data[0],
		Timestamp:  binary.BigEndian.Uint32(data[1:5]),
	}

	copy(payload.Nonce[:], data[5:9])
	copy(payload.Checksum[:], data[9:13])

	return payload, nil
}

// GetTemplateID returns the template ID string
func (cpm *CompactPayloadManager) GetTemplateID(payload *CompactPayload) (string, error) {
	templateID, exists := cpm.reverseMapping[payload.TemplateID]
	if !exists {
		return "", fmt.Errorf("unknown template number: %d", payload.TemplateID)
	}
	return templateID, nil
}

// GetTimestamp returns the timestamp as time.Time
func (cp *CompactPayload) GetTimestamp() time.Time {
	return time.Unix(int64(cp.Timestamp), 0)
}

// Validate checks if the payload is valid
func (cpm *CompactPayloadManager) Validate(payload *CompactPayload) error {
	// Check template ID is valid
	if _, exists := cpm.reverseMapping[payload.TemplateID]; !exists {
		return fmt.Errorf("invalid template ID: %d", payload.TemplateID)
	}

	// Check timestamp is reasonable (not too far in past or future)
	now := time.Now()
	timestamp := payload.GetTimestamp()

	if timestamp.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("timestamp too old: %v", timestamp)
	}

	if timestamp.After(now.Add(1 * time.Hour)) {
		return fmt.Errorf("timestamp too far in future: %v", timestamp)
	}

	return nil
}

// hexToByte converts a hex character to byte value
func hexToByte(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10
	default:
		return 0
	}
}

// GetPayloadSizeBits returns the size of compact payload in bits
func (cpm *CompactPayloadManager) GetPayloadSizeBits() int {
	return 13 * 8 // 104 bits total
}
