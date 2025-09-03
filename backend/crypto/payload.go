package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/evdog/clankertrap/backend/version"
)

// PayloadFields contains the structured payload data
type PayloadFields struct {
	Version     string     `json:"ver"`
	TenantID    string     `json:"tenant_id"`
	TemplateID  string     `json:"template_id"`
	IssuedAt    time.Time  `json:"issued_at"`
	Expiry      *time.Time `json:"expiry"`
	Nonce       string     `json:"nonce"`
	AssetDigest string     `json:"asset_digest"`
	PolicyHash  string     `json:"policy_hash"`
}

// SignedPayload contains the payload and signature
type SignedPayload struct {
	Fields     PayloadFields `json:"payload_fields"`
	Signature  string        `json:"signature"`
	PayloadB64 string        `json:"payload_b64"`
}

// Signer handles payload signing and verification
type Signer struct {
	keyPair *KeyPair
}

// NewSigner creates a new payload signer
func NewSigner(keyPair *KeyPair) *Signer {
	return &Signer{
		keyPair: keyPair,
	}
}

// CreatePayload creates a new payload with the given parameters
func CreatePayload(tenantID, templateID string, nonce string, assetDigest, policyHash string) PayloadFields {
	return PayloadFields{
		Version:     version.PayloadVersion,
		TenantID:    tenantID,
		TemplateID:  templateID,
		IssuedAt:    time.Now().UTC(),
		Expiry:      nil, // No expiry in POC
		Nonce:       nonce,
		AssetDigest: assetDigest,
		PolicyHash:  policyHash,
	}
}

// CreateCanonicalString creates the canonical string representation for signing
func (pf *PayloadFields) CreateCanonicalString() string {
	expiryStr := "-"
	if pf.Expiry != nil {
		expiryStr = pf.Expiry.Format(time.RFC3339)
	}

	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s",
		pf.Version,
		pf.TenantID,
		pf.TemplateID,
		pf.IssuedAt.Format(time.RFC3339),
		expiryStr,
		pf.Nonce,
		pf.AssetDigest,
		pf.PolicyHash,
	)
}

// SignPayload signs a payload and returns the complete signed payload
func (s *Signer) SignPayload(fields PayloadFields) (*SignedPayload, error) {
	canonical := fields.CreateCanonicalString()

	// Sign the canonical string
	signature := ed25519.Sign(s.keyPair.PrivateKey, []byte(canonical))
	signatureHex := "ed25519:" + hex.EncodeToString(signature)

	// Create the complete payload (canonical + "|" + signature)
	completePayload := canonical + "|" + signatureHex

	// Base64 encode the complete payload
	payloadB64 := base64.StdEncoding.EncodeToString([]byte(completePayload))

	return &SignedPayload{
		Fields:     fields,
		Signature:  signatureHex,
		PayloadB64: payloadB64,
	}, nil
}

// VerifyPayload verifies a signed payload
func (s *Signer) VerifyPayload(payloadB64 string) (*PayloadFields, bool, error) {
	// Decode base64
	payloadBytes, err := base64.StdEncoding.DecodeString(payloadB64)
	if err != nil {
		return nil, false, fmt.Errorf("failed to decode base64 payload: %w", err)
	}

	payload := string(payloadBytes)

	// Split on the last "|" to separate canonical string and signature
	lastPipe := strings.LastIndex(payload, "|ed25519:")
	if lastPipe == -1 {
		return nil, false, fmt.Errorf("invalid payload format: no signature found")
	}

	canonical := payload[:lastPipe]
	signatureHex := payload[lastPipe+1:] // Skip the "|"

	// Parse signature
	if !strings.HasPrefix(signatureHex, "ed25519:") {
		return nil, false, fmt.Errorf("invalid signature format: expected ed25519 prefix")
	}

	signatureBytes, err := hex.DecodeString(signatureHex[8:]) // Skip "ed25519:"
	if err != nil {
		return nil, false, fmt.Errorf("failed to decode signature: %w", err)
	}

	// Verify signature
	valid := ed25519.Verify(s.keyPair.PublicKey, []byte(canonical), signatureBytes)

	// Parse canonical string back to fields
	fields, err := ParseCanonicalString(canonical)
	if err != nil {
		return nil, false, fmt.Errorf("failed to parse canonical string: %w", err)
	}

	return fields, valid, nil
}

// ParseCanonicalString parses a canonical string back into PayloadFields
func ParseCanonicalString(canonical string) (*PayloadFields, error) {
	parts := strings.Split(canonical, "|")
	if len(parts) != 8 {
		return nil, fmt.Errorf("invalid canonical string: expected 8 parts, got %d", len(parts))
	}

	fields := &PayloadFields{
		Version:     parts[0],
		TenantID:    parts[1],
		TemplateID:  parts[2],
		Nonce:       parts[5],
		AssetDigest: parts[6],
		PolicyHash:  parts[7],
	}

	// Parse IssuedAt
	issuedAt, err := time.Parse(time.RFC3339, parts[3])
	if err != nil {
		return nil, fmt.Errorf("failed to parse issued_at: %w", err)
	}
	fields.IssuedAt = issuedAt

	// Parse Expiry (if not "-")
	if parts[4] != "-" {
		expiry, err := time.Parse(time.RFC3339, parts[4])
		if err != nil {
			return nil, fmt.Errorf("failed to parse expiry: %w", err)
		}
		fields.Expiry = &expiry
	}

	return fields, nil
}

// ComputeAssetDigest computes SHA256 digest for asset data
func ComputeAssetDigest(data []byte) string {
	hash := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(hash[:])
}

// ComputePolicyHash computes SHA256 hash for template policy
func ComputePolicyHash(templateText string) string {
	hash := sha256.Sum256([]byte(templateText))
	return "sha256:" + hex.EncodeToString(hash[:])
}

// GenerateNonce generates a random nonce for the payload
func GenerateNonce() (string, error) {
	// Generate 16 random bytes
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	return hex.EncodeToString(nonce), nil
}
