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
