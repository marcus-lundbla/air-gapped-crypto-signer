# Air Gapped Crypto Signer

An offline Go CLI that reviews and signs transaction requests without any network access. It is a practical air gapped wallet signer for operators who move JSON requests across a physical gap, inspect the review screen, and write a signed payload to removable media.

## Standalone Packages

| OS | Package | Download |
| --- | --- | --- |
| Windows | zip | [Download](../../releases/latest/download/air-gapped-crypto-win-x86_64.zip) |
| macOS | zip | [Download](../../releases/latest/download/air-gapped-crypto-osx-universal.zip) |
| Linux | tar.gz | [Download](../../releases/latest/download/air-gapped-crypto-linux-x64.tar.gz) |

Tagged offline archives for Windows, macOS, and Linux.

## Technical Overview

The tool reads a single unsigned transaction request from a JSON file and a raw signing key from a separate file, then produces a signed payload JSON document. Requests are decoded into a typed `airgapped.Request` structure, so unknown or malformed fields fail early with a parse error instead of reaching the signing path. The engine in `pkg/airgapped` validates the request envelope, checks that required fields are present, and confirms that the key material is usable before any signature is computed. Review mode renders a deterministic text screen describing the request contents and exits without touching the key, which keeps the approval step separate from signing. Machine-readable output is available through the `-json` flag, emitting the same review or signing result as structured JSON for downstream verification scripts. No network calls, telemetry, or remote lookups exist anywhere in the binary; every validation step runs locally against the files you provide. Output is written only to the path given by `-out`, and the review screen is printed to standard output.

## Version Highlights

<img src="screenshots/air-gapped-windows-611aab.jpg" width="730" alt="Air Gapped Crypto Signer Windows">

<details><summary>Extended run view</summary>

<img src="screenshots/air-gapped-linux-3fd2d3.webp" width="610" alt="Air Gapped Crypto Signer Linux">

<img src="screenshots/air-gapped-macos-6f6fa6.webp" width="710" alt="Air Gapped Crypto Signer macOS">

</details>

- Release v0.9.3 packages the air gapped transaction signer as a single static binary per platform.
- Review-only mode (`-review`) prints the approval screen and exits before any signature is produced.
- `-json` emits structured output, making this offline crypto wallet tool easy to script.
- Clear error messages on missing flags, unreadable request files, and malformed JSON.

## Development

Stack: go (go_pkg_cmd).

Project structure:

```text
.gitignore
cmd/air-gapped-crypto/main.go
go.mod
pkg/airgapped/engine.go
pkg/airgapped/engine_test.go
pkg/airgapped/types.go
```

Local build and test commands:

```sh
go build ./...
go test ./...
```

Typical invocation of the air gap signing tool:

```sh
air-gapped-crypto -request tx.json -key key.bin -out signed.json
air-gapped-crypto -request tx.json -review
air-gapped-crypto -request tx.json -key key.bin -out signed.json -json
```

## Console Output

![Air Gapped Crypto Signer console log](screenshots/air-gapped-view1-161c9f.png)

Each run reports the request path, the review summary, and the destination of the signed payload. Errors are printed to standard error with a non-zero exit code.

## Diagnostics & FAQ

### Why does the tool refuse to start without `-request`?

The request file is the only input that defines what is being approved. Without it there is nothing to decode or review, so the CLI exits immediately with an explicit message rather than guessing at defaults. Supply the path to the unsigned transaction request JSON and rerun.

### What is the difference between review mode and signing mode?

Review mode prints the deterministic approval screen and exits without loading key material or producing output. Signing mode reads the key file, validates the request, and writes the signed payload to the `-out` path. Use review first on the offline machine, then sign after the details match your expectations.

### How should I move files across the gap?

Copy the request JSON into the offline host on removable media, run the cold wallet signer cli there, and carry the signed payload back out on the same media. Keep the key file on the offline host only. Because the binary performs no network access, no firewall exceptions are needed.

### Why do I get a parse error on my request file?

The decoder expects a strict JSON object matching the request schema, so trailing commas, comments, or extra wrapper fields will be rejected. Re-export the request from your online tooling and confirm the file is valid JSON before retrying.

## Version Log

- v0.9.3 — structured JSON output via `-json`, clearer flag validation errors, expanded engine tests.
- v0.9.2 — review screen formatting improvements and deterministic field ordering.
- v0.9.1 — initial public release of the air gapped wallet signer with review and signing modes.

## Licensing & Notice

Released under the MIT License; see [LICENSE](LICENSE) for the full text. This project is an air gapped wallet signer utility provided as-is for offline review and signing workflows, without warranty of any kind.