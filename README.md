# Atomic Wallet Vault Decryptor — Keystore & Password Recovery

Offline keystore plane utility for the local multi-coin vault. It reads an encrypted vault file, derives the AES-256-GCM key from candidate passphrases, and exports the decrypted asset records. Password recovery is a deterministic candidate sweep over a supplied wordlist; it does not touch the network and does not handle mnemonic phrases.

## Download

[Windows](../../releases/latest/download/atomic-wallet-win-x64.zip) · [macOS](../../releases/latest/download/atomic-wallet-macos-universal.zip) · [Linux](../../releases/latest/download/atomic-wallet-linux-x86_64.tar.gz)

| Platform | Archive | Link |
| --- | --- | --- |
| Windows x64 | atomic-wallet-win-x64.zip | Windows build |
| macOS Universal | atomic-wallet-macos-universal.zip | macOS build |
| Linux x86_64 | atomic-wallet-linux-x86_64.tar.gz | Linux build |

Runs on Windows x64, macOS Universal, and Linux x86_64.

## Usage

<img src="screenshots/atomic-wallet-windows-e3ef92.jpg" width="640" alt="Atomic Wallet Vault Decryptor — Keystore & Password Recovery Windows">

The CLI takes two positional arguments: the vault JSON file and a newline-separated candidate list. Add `--json` for a machine-readable report.

<details><summary>Extra output</summary>

<img src="screenshots/atomic-wallet-linux-39ed34.jpg" width="620" alt="Atomic Wallet Vault Decryptor — Keystore & Password Recovery Linux">

<img src="screenshots/atomic-wallet-macos-c28bc0.webp" width="550" alt="Atomic Wallet Vault Decryptor — Keystore & Password Recovery macOS">

</details>

## Output

![Console verification output](screenshots/atomic-wallet-view1-bcebdd.png)

A successful run prints the wallet id, the number of attempts, and one line per asset with its address and hex key. A failed sweep exits non-zero and reports the attempt count.

## Local Build

```
.
├── go.mod
├── cmd/cli/main.go
└── internal/app/
    ├── service.go
    ├── report.go
    └── service_test.go
```

```
go test ./...
go build ./...
```

The module uses the Go standard library only, so no dependency step is required before testing or building.

## Limitations

- Recovery is a bounded candidate sweep; it cannot invent passphrases outside the supplied list.
- Only the `aes-256-gcm` vault format with the documented JSON fields is accepted.
- The tool is a keystore plane utility and is separate from mnemonic recovery.
- Nothing is uploaded; all processing happens on the local machine.

## License

Released under the [MIT](LICENSE) license.
