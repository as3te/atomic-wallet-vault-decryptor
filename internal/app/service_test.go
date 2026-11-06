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
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatalf("gcm: %v", err)
	}
	plain, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	sealed := gcm.Seal(nil, nonce, plain, nil)
	return Vault{
		Version:    1,
		Cipher:     "aes-256-gcm",
		Iterations: 3,
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Nonce:      base64.StdEncoding.EncodeToString(nonce),
		Payload:    base64.StdEncoding.EncodeToString(sealed),
	}
}

func TestRecoverPasswordFindsCandidate(t *testing.T) {
	body := DecryptedVault{
		WalletID: "wallet-42",
		Assets: []AssetEntry{
			{Asset: "BTC", Address: "addr-btc", Key: "deadbeef"},
			{Asset: "ETH", Address: "addr-eth", Key: "cafebabe"},
		},
	}
	vault := buildVault(t, "correct-horse", body)
	candidates := []string{"wrong-one", "another-miss", "correct-horse"}
	result, err := RecoverPassword(vault, candidates)
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	if !result.Recovered || result.Password != "correct-horse" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Attempts != 3 {
		t.Fatalf("attempts = %d, want 3", result.Attempts)
	}
	if result.Vault.WalletID != "wallet-42" {
		t.Fatalf("wallet id = %q", result.Vault.WalletID)
	}
}

func TestWriteReportListsAssetsSorted(t *testing.T) {
	body := DecryptedVault{
		WalletID: "wallet-7",
		Assets: []AssetEntry{
			{Asset: "ZEC", Address: "addr-z", Key: "abcd"},
			{Asset: "ADA", Address: "addr-a", Key: "ef01"},
		},
	}
	vault := buildVault(t, "open-sesame", body)
	result, err := RecoverPassword(vault, []string{"open-sesame"})
	if err != nil {
		t.Fatalf("recover: %v", err)
	}
	var buf bytes.Buffer
	if err := WriteReport(&buf, result); err != nil {
		t.Fatalf("write report: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "status: decrypted") {
		t.Fatalf("missing status line: %s", out)
	}
	adaIdx := strings.Index(out, "- ADA |")
	zecIdx := strings.Index(out, "- ZEC |")
	if adaIdx < 0 || zecIdx < 0 || adaIdx > zecIdx {
		t.Fatalf("assets not sorted: %s", out)
	}
}
