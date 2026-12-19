package app

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Vault struct {
	Version    int    `json:"version"`
	Cipher     string `json:"cipher"`
	Iterations int    `json:"iterations"`
	Salt       string `json:"salt"`
	Nonce      string `json:"nonce"`
	Payload    string `json:"payload"`
}

type AssetEntry struct {
	Asset   string `json:"asset"`
	Address string `json:"address"`
	Key     string `json:"key"`
}

type DecryptedVault struct {
	WalletID string       `json:"wallet_id"`
	Assets   []AssetEntry `json:"assets"`
}

type DecryptResult struct {
	Vault      DecryptedVault
	Password   string
	Attempts   int
	Recovered  bool
	SourcePath string
}

var ErrNoPassword = errors.New("no candidate password matched the vault")

func LoadVault(path string) (Vault, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Vault{}, err
	}
	return ParseVault(data)
}

func ParseVault(data []byte) (Vault, error) {
	var vault Vault
	if err := json.Unmarshal(data, &vault); err != nil {
		return Vault{}, err
	}
	if vault.Cipher != "aes-256-gcm" {
		return Vault{}, fmt.Errorf("unsupported cipher %q", vault.Cipher)
	}
	if vault.Iterations < 1 {
		return Vault{}, errors.New("invalid iteration count")
	}
	if vault.Salt == "" || vault.Nonce == "" || vault.Payload == "" {
		return Vault{}, errors.New("incomplete vault material")
	}
	return vault, nil
}

func deriveKey(password string, salt []byte, iterations int) []byte {
	material := append([]byte(password), salt...)
	digest := sha256.Sum256(material)
	key := digest[:]
	for i := 1; i < iterations; i++ {
		next := sha256.Sum256(append(append([]byte{}, key...), salt...))
		key = next[:]
	}
	return key
}

func DecryptVault(vault Vault, password string) (DecryptedVault, error) {
	salt, err := base64.StdEncoding.DecodeString(vault.Salt)
	if err != nil {
		return DecryptedVault{}, fmt.Errorf("decode salt: %w", err)
	}
	nonce, err := base64.StdEncoding.DecodeString(vault.Nonce)
	if err != nil {
		return DecryptedVault{}, fmt.Errorf("decode nonce: %w", err)
	}
	payload, err := base64.StdEncoding.DecodeString(vault.Payload)
	if err != nil {
		return DecryptedVault{}, fmt.Errorf("decode payload: %w", err)
	}
	key := deriveKey(password, salt, vault.Iterations)
	block, err := aes.NewCipher(key)
	if err != nil {
		return DecryptedVault{}, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return DecryptedVault{}, err
	}
	plain, err := gcm.Open(nil, nonce, payload, nil)
	if err != nil {
		return DecryptedVault{}, errors.New("vault authentication failed")
	}
	var out DecryptedVault
	if err := json.Unmarshal(plain, &out); err != nil {
		return DecryptedVault{}, fmt.Errorf("decode vault body: %w", err)
	}
	return out, nil
}

func RecoverPassword(vault Vault, candidates []string) (DecryptResult, error) {
	for idx, candidate := range candidates {
		body, err := DecryptVault(vault, candidate)
		if err == nil {
			return DecryptResult{
				Vault:     body,
				Password:  candidate,
				Attempts:  idx + 1,
				Recovered: true,
			}, nil
		}
	}
	return DecryptResult{Attempts: len(candidates)}, ErrNoPassword
}

func LoadCandidates(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out, nil
}

func FormatKey(raw string) string {
	decoded, err := hex.DecodeString(raw)
	if err != nil {
		return raw
	}
	return hex.EncodeToString(decoded)
}
