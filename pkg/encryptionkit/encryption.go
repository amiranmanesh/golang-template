package encryptionkit

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
)

//
// ────────────────────────────────────────────────
// 🔐 SECTION 1 — AES Encryption / Decryption
// ────────────────────────────────────────────────
//

// AESEncrypt encrypts plain text using AES-256-CBC and returns Base64 output.
func AESEncrypt(plainText, base64Key, base64IV string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(base64Key)
	if err != nil {
		return "", fmt.Errorf("invalid AES key: %w", err)
	}

	iv, err := base64.StdEncoding.DecodeString(base64IV)
	if err != nil {
		return "", fmt.Errorf("invalid AES IV: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	plain := []byte(plainText)
	plain = pkcs7Pad(plain, aes.BlockSize)

	cipherText := make([]byte, len(plain))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(cipherText, plain)

	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// AESDecrypt decrypts Base64 cipher text using AES-256-CBC.
func AESDecrypt(base64Cipher, base64Key, base64IV string) (string, error) {
	key, err := base64.StdEncoding.DecodeString(base64Key)
	if err != nil {
		return "", fmt.Errorf("invalid AES key: %w", err)
	}

	iv, err := base64.StdEncoding.DecodeString(base64IV)
	if err != nil {
		return "", fmt.Errorf("invalid AES IV: %w", err)
	}

	cipherData, err := base64.StdEncoding.DecodeString(base64Cipher)
	if err != nil {
		return "", fmt.Errorf("invalid Base64 cipher: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	if len(cipherData)%aes.BlockSize != 0 {
		return "", errors.New("ciphertext is not a multiple of the block size")
	}

	plain := make([]byte, len(cipherData))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plain, cipherData)
	plain = pkcs7Unpad(plain)

	return string(plain), nil
}

// pkcs7Pad adds PKCS7 padding to data.
func pkcs7Pad(data []byte, blockSize int) []byte {
	padLen := blockSize - (len(data) % blockSize)
	padding := bytes.Repeat([]byte{byte(padLen)}, padLen)
	return append(data, padding...)
}

// pkcs7Unpad removes PKCS7 padding.
func pkcs7Unpad(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}
	padLen := int(data[len(data)-1])
	if padLen > len(data) {
		return data
	}
	return data[:len(data)-padLen]
}

//
// ────────────────────────────────────────────────
// 🧾 SECTION 2 — RSA Utilities
// ────────────────────────────────────────────────
//

// EncryptRSA encrypts data with PEM public key.
func EncryptRSA(publicKeyPem string, data []byte) (string, error) {
	block, _ := pem.Decode([]byte(publicKeyPem))
	if block == nil {
		return "", errors.New("failed to decode public key PEM")
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("parse public key error: %w", err)
	}

	rsaPub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return "", errors.New("not a valid RSA public key")
	}

	cipherText, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, rsaPub, data, nil)
	if err != nil {
		return "", fmt.Errorf("RSA encrypt error: %w", err)
	}

	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// DecryptRSA decrypts Base64 cipher using PEM private key.
func DecryptRSA(privateKeyPem, base64Cipher string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPem))
	if block == nil {
		return "", errors.New("failed to decode private key PEM")
	}

	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("parse private key error: %w", err)
	}

	cipherData, err := base64.StdEncoding.DecodeString(base64Cipher)
	if err != nil {
		return "", fmt.Errorf("invalid base64 cipher: %w", err)
	}

	plain, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, priv, cipherData, nil)
	if err != nil {
		return "", fmt.Errorf("RSA decrypt error: %w", err)
	}

	return string(plain), nil
}

//
// ────────────────────────────────────────────────
// 🔑 SECTION 3 — Hash & Signature Helpers
// ────────────────────────────────────────────────
//

// SHA256Hex returns a hex-encoded SHA-256 hash.
func SHA256Hex(input string) string {
	sum := sha256.Sum256([]byte(input))
	return hex.EncodeToString(sum[:])
}

// SHA256Base64 returns Base64-encoded SHA-256 hash.
func SHA256Base64(input string) string {
	if len(input) == 0 {
		return ""
	}
	sum := sha256.Sum256([]byte(input))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func SHA256Base64FromAny(input any) string {
	inputByte, _ := json.Marshal(input)
	return SHA256Base64(string(inputByte))
}

// GenerateRSAKeyPair creates a new RSA private/public key pair (PEM encoded).
func GenerateRSAKeyPair(bits int) (privateKeyPEM, publicKeyPEM string, err error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return "", "", err
	}

	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privPem := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes})

	pubBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return "", "", err
	}
	pubPem := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes})

	return string(privPem), string(pubPem), nil
}

// GenerateAES256KeyIV generates a secure random AES-256 key & IV.
func GenerateAES256KeyIV() (keyIV, key, iv string, err error) {
	keyBytes := make([]byte, 32)
	ivBytes := make([]byte, 16)

	if _, err = rand.Read(keyBytes); err != nil {
		return "", "", "", fmt.Errorf("failed to generate key: %w", err)
	}
	if _, err = rand.Read(ivBytes); err != nil {
		return "", "", "", fmt.Errorf("failed to generate iv: %w", err)
	}

	key = base64.StdEncoding.EncodeToString(keyBytes)
	iv = base64.StdEncoding.EncodeToString(ivBytes)
	keyIV = fmt.Sprintf("%s:%s", key, iv)
	return
}

//
// ────────────────────────────────────────────────
// 🧩 SECTION 4 — Utility Helpers
// ────────────────────────────────────────────────
//

// RandomBytes returns securely generated random bytes.
func RandomBytes(length int) ([]byte, error) {
	b := make([]byte, length)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return nil, err
	}
	return b, nil
}

// RandomBase64 returns a random Base64 string with given byte length.
func RandomBase64(length int) (string, error) {
	b, err := RandomBytes(length)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}
