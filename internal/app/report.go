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
