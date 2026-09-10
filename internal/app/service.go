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
