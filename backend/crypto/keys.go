package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// KeyPair represents an Ed25519 key pair
type KeyPair struct {
	KeyID      string
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

// KeyManager handles key generation, storage, and loading
type KeyManager struct {
	keyPath string
}

// NewKeyManager creates a new key manager
func NewKeyManager(keyPath string) *KeyManager {
	return &KeyManager{
		keyPath: keyPath,
	}
}

// GenerateKeyPair generates a new Ed25519 key pair
func (km *KeyManager) GenerateKeyPair(keyID string) (*KeyPair, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate Ed25519 key pair: %w", err)
	}

	return &KeyPair{
		KeyID:      keyID,
		PublicKey:  publicKey,
		PrivateKey: privateKey,
	}, nil
}

// SaveKeyPair saves a key pair to disk
func (km *KeyManager) SaveKeyPair(keyPair *KeyPair) error {
	// Ensure the directory exists - use the base keyPath as the directory
	keyDir := km.keyPath
	if filepath.Ext(km.keyPath) != "" {
		keyDir = filepath.Dir(km.keyPath)
	}
	if err := os.MkdirAll(keyDir, 0755); err != nil {
		return fmt.Errorf("failed to create key directory: %w", err)
	}

	// Save private key (hex encoded)
	privateKeyHex := hex.EncodeToString(keyPair.PrivateKey)
	privateKeyPath := km.getPrivateKeyPath(keyPair.KeyID)

	if err := os.WriteFile(privateKeyPath, []byte(privateKeyHex), 0600); err != nil {
		return fmt.Errorf("failed to save private key: %w", err)
	}

	// Save public key (hex encoded)
	publicKeyHex := hex.EncodeToString(keyPair.PublicKey)
	publicKeyPath := km.getPublicKeyPath(keyPair.KeyID)

	if err := os.WriteFile(publicKeyPath, []byte(publicKeyHex), 0644); err != nil {
		return fmt.Errorf("failed to save public key: %w", err)
	}

	return nil
}

// LoadKeyPair loads a key pair from disk
func (km *KeyManager) LoadKeyPair(keyID string) (*KeyPair, error) {
	privateKeyPath := km.getPrivateKeyPath(keyID)
	publicKeyPath := km.getPublicKeyPath(keyID)

	// Load private key
	privateKeyData, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	privateKeyBytes, err := hex.DecodeString(string(privateKeyData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	if len(privateKeyBytes) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("invalid private key size: expected %d, got %d", ed25519.PrivateKeySize, len(privateKeyBytes))
	}

	// Load public key
	publicKeyData, err := os.ReadFile(publicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key: %w", err)
	}

	publicKeyBytes, err := hex.DecodeString(string(publicKeyData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key: %w", err)
	}

	if len(publicKeyBytes) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid public key size: expected %d, got %d", ed25519.PublicKeySize, len(publicKeyBytes))
	}

	return &KeyPair{
		KeyID:      keyID,
		PublicKey:  ed25519.PublicKey(publicKeyBytes),
		PrivateKey: ed25519.PrivateKey(privateKeyBytes),
	}, nil
}

// KeyExists checks if a key pair exists on disk
func (km *KeyManager) KeyExists(keyID string) bool {
	privateKeyPath := km.getPrivateKeyPath(keyID)
	publicKeyPath := km.getPublicKeyPath(keyID)

	_, err1 := os.Stat(privateKeyPath)
	_, err2 := os.Stat(publicKeyPath)

	return err1 == nil && err2 == nil
}

// GetOrCreateKeyPair gets an existing key pair or creates a new one
func (km *KeyManager) GetOrCreateKeyPair(keyID string) (*KeyPair, error) {
	if km.KeyExists(keyID) {
		return km.LoadKeyPair(keyID)
	}

	keyPair, err := km.GenerateKeyPair(keyID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate key pair: %w", err)
	}

	if err := km.SaveKeyPair(keyPair); err != nil {
		return nil, fmt.Errorf("failed to save key pair: %w", err)
	}

	return keyPair, nil
}

// GetPublicKeyHex returns the public key as a hex string
func (kp *KeyPair) GetPublicKeyHex() string {
	return hex.EncodeToString(kp.PublicKey)
}

// GetPrivateKeyHex returns the private key as a hex string
func (kp *KeyPair) GetPrivateKeyHex() string {
	return hex.EncodeToString(kp.PrivateKey)
}

// getPrivateKeyPath returns the path for the private key file
func (km *KeyManager) getPrivateKeyPath(keyID string) string {
	return filepath.Join(km.keyPath, fmt.Sprintf("%s.priv", keyID))
}

// getPublicKeyPath returns the path for the public key file
func (km *KeyManager) getPublicKeyPath(keyID string) string {
	return filepath.Join(km.keyPath, fmt.Sprintf("%s.pub", keyID))
}
