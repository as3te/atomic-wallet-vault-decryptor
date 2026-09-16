package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/as3te/atomic-wallet-vault-decryptor/internal/app"
)

func main() {
	jsonOut := flag.Bool("json", false, "emit JSON report")
	flag.Parse()
	args := flag.Args()
	if len(args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: atomic-wallet-vault [--json] <vault.json> <candidates.txt>")
		os.Exit(2)
	}
	vault, err := app.LoadVault(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "vault error: %v\n", err)
		os.Exit(1)
	}
	candidates, err := app.LoadCandidates(args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "candidate error: %v\n", err)
		os.Exit(1)
	}
	result, err := app.RecoverPassword(vault, candidates)
	if err != nil && !errors.Is(err, app.ErrNoPassword) {
		fmt.Fprintf(os.Stderr, "recovery error: %v\n", err)
		os.Exit(1)
	}
	result.SourcePath = args[0]
	if *jsonOut {
		data, marshalErr := app.MarshalReport(result)
		if marshalErr != nil {
			fmt.Fprintf(os.Stderr, "report error: %v\n", marshalErr)
			os.Exit(1)
		}
		fmt.Println(string(data))
	} else if writeErr := app.WriteReport(os.Stdout, result); writeErr != nil {
		fmt.Fprintf(os.Stderr, "report error: %v\n", writeErr)
		os.Exit(1)
	}
	if !result.Recovered {
		os.Exit(1)
	}
}
