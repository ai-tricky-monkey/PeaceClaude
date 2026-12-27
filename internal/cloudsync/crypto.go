package cloudsync

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	VaultVersion         = 1
	VaultAlgorithm       = "PBKDF2-SHA256-AES-256-GCM"
	DefaultKDFIterations = 600_000
	MinKDFIterations     = 10_000
	MaxKDFIterations     = 5_000_000
	CanaryPlaintext      = "peaceclaude-vault-v1-ok"
	CanaryAAD            = "manifest.json#vault_canary"
	saltSize             = 16
	nonceSize            = 12
	aesKeySize           = 32
)

// VaultEnvelope stores end-to-end encrypted data committed to the user's private GitHub repo.
type VaultEnvelope struct {
	Version       int       `json:"version"`
	Alg           string    `json:"alg"`
	KDFIter       int       `json:"kdf_iter"`
	SaltB64       string    `json:"salt_b64"`
	NonceB64      string    `json:"nonce_b64"`
	AAD           string    `json:"aad"`
	CiphertextB64 string    `json:"ciphertext_b64"`
	UpdatedAt     time.Time `json:"updated_at"`
	UpdatedByHost string    `json:"updated_by_host,omitempty"`
}

func RandomSalt() ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("generate salt: %w", err)
	}
	return salt, nil
}

// DeriveKey derives a 32-byte AES-256 key from passphrase using Go stdlib crypto/pbkdf2 (SHA-256).
func DeriveKey(passphrase string, salt []byte, iter int) ([]byte, error) {
	if strings.TrimSpace(passphrase) == "" {
		return nil, errors.New("主口令不能为空")
	}
	if len(salt) < 8 {
		return nil, errors.New("无效的 KDF salt")
	}
	if iter < MinKDFIterations || iter > MaxKDFIterations {
		return nil, fmt.Errorf("PBKDF2 迭代次数越界: %d", iter)
	}
	key, err := pbkdf2.Key(sha256.New, passphrase, salt, iter, aesKeySize)
	if err != nil {
		return nil, fmt.Errorf("pbkdf2 derive key: %w", err)
	}
	return key, nil
}

// EncryptWithKey encrypts plaintext using AES-256-GCM bound to aad and returns a VaultEnvelope.
func EncryptWithKey(key, salt []byte, iter int, aad, hostID string, plaintext []byte) (*VaultEnvelope, error) {
	if len(key) != aesKeySize {
		return nil, fmt.Errorf("invalid AES key length: %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, nonceSize)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}
	ct := gcm.Seal(nil, nonce, plaintext, []byte(aad))
	return &VaultEnvelope{
		Version:       VaultVersion,
		Alg:           VaultAlgorithm,
		KDFIter:       iter,
		SaltB64:       base64.StdEncoding.EncodeToString(salt),
		NonceB64:      base64.StdEncoding.EncodeToString(nonce),
		AAD:           aad,
		CiphertextB64: base64.StdEncoding.EncodeToString(ct),
		UpdatedAt:     time.Now().UTC(),
		UpdatedByHost: strings.TrimSpace(hostID),
	}, nil
}

// DecryptWithKey verifies version, algorithm, AAD, and GCM tag before returning plaintext.
func DecryptWithKey(key []byte, expectedAAD string, env *VaultEnvelope) ([]byte, error) {
	if env == nil {
		return nil, errors.New("加密信封为空")
	}
	if len(key) != aesKeySize {
		return nil, errors.New("保险箱密钥长度无效")
	}
	if env.Version != VaultVersion {
		return nil, fmt.Errorf("不支持的加密信封版本: %d", env.Version)
	}
	if env.Alg != VaultAlgorithm {
		return nil, fmt.Errorf("不支持的加密算法: %s", env.Alg)
	}
	if expectedAAD != "" && env.AAD != expectedAAD {
		return nil, fmt.Errorf("密文 AAD 绑定不匹配（期望 %q，实际 %q）", expectedAAD, env.AAD)
	}
	nonce, err := base64.StdEncoding.DecodeString(env.NonceB64)
	if err != nil || len(nonce) != nonceSize {
		return nil, errors.New("加密信封 nonce 无效")
	}
	ct, err := base64.StdEncoding.DecodeString(env.CiphertextB64)
	if err != nil || len(ct) == 0 {
		return nil, errors.New("加密信封密文无效")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	pt, err := gcm.Open(nil, nonce, ct, []byte(env.AAD))
	if err != nil {
		return nil, errors.New("解密失败：主口令错误或密文已被篡改")
	}
	return pt, nil
}

// BuildCanary derives a vault key with a fresh salt and encrypts the canary marker.
func BuildCanary(passphrase, hostID string, iter int) (*VaultEnvelope, []byte, []byte, error) {
	if iter == 0 {
		iter = DefaultKDFIterations
	}
	salt, err := RandomSalt()
	if err != nil {
		return nil, nil, nil, err
	}
	key, err := DeriveKey(passphrase, salt, iter)
	if err != nil {
		return nil, nil, nil, err
	}
	env, err := EncryptWithKey(key, salt, iter, CanaryAAD, hostID, []byte(CanaryPlaintext))
	if err != nil {
		return nil, nil, nil, err
	}
	return env, key, salt, nil
}

// VerifyCanary verifies that key successfully decrypts the manifest canary.
func VerifyCanary(key []byte, canary *VaultEnvelope) error {
	pt, err := DecryptWithKey(key, CanaryAAD, canary)
	if err != nil {
		return err
	}
	if string(pt) != CanaryPlaintext {
		return errors.New("保险箱校验值不匹配")
	}
	return nil
}

// DecodeEnvelopeSalt extracts the KDF salt and iteration count from an envelope.
func DecodeEnvelopeSalt(env *VaultEnvelope) ([]byte, int, error) {
	if env == nil {
		return nil, 0, errors.New("加密信封为空")
	}
	salt, err := base64.StdEncoding.DecodeString(env.SaltB64)
	if err != nil || len(salt) < 8 {
		return nil, 0, errors.New("加密信封 salt 无效")
	}
	iter := env.KDFIter
	if iter == 0 {
		iter = DefaultKDFIterations
	}
	return salt, iter, nil
}
