# Atomic Wallet Vault Decryptor — Keystore & Password Recovery

Offline keystore plane utility for the local multi-coin vault. It reads an encrypted vault file, derives the AES-256-GCM key from candidate passphrases, and exports the decrypted asset records. Password recovery is a deterministic candidate sweep over a supplied wordlist; it does not touch the network and does not handle mnemonic phrases.

## Download
