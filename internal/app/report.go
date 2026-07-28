package app

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

func WriteReport(w io.Writer, result DecryptResult) error {
	if !result.Recovered {
		_, err := fmt.Fprintf(w, "status: failed\nattempts: %d\n", result.Attempts)
		return err
	}
	entries := append([]AssetEntry(nil), result.Vault.Assets...)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Asset < entries[j].Asset
	})
	var b strings.Builder
	fmt.Fprintf(&b, "status: decrypted\n")
	fmt.Fprintf(&b, "wallet: %s\n", result.Vault.WalletID)
	fmt.Fprintf(&b, "attempts: %d\n", result.Attempts)
	fmt.Fprintf(&b, "assets: %d\n", len(entries))
	for _, entry := range entries {
		fmt.Fprintf(&b, "- %s | %s | %s\n", entry.Asset, entry.Address, FormatKey(entry.Key))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func MarshalReport(result DecryptResult) ([]byte, error) {
	type export struct {
		Status   string       `json:"status"`
		WalletID string       `json:"wallet_id"`
		Attempts int          `json:"attempts"`
		Assets   []AssetEntry `json:"assets"`
	}
	payload := export{
		Status:   "failed",
		WalletID: result.Vault.WalletID,
		Attempts: result.Attempts,
		Assets:   result.Vault.Assets,
	}
	if result.Recovered {
		payload.Status = "decrypted"
	}
	return json.MarshalIndent(payload, "", "  ")
}
