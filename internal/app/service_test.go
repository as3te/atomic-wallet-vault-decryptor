package app

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func buildVault(t *testing.T, passphrase string, body DecryptedVault) Vault {
	t.Helper()
	salt := []byte("vault-salt-001")
	nonce := []byte("nonce-123456")
	key := deriveKey(passphrase, salt, 3)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatalf("cipher: %v", err)
