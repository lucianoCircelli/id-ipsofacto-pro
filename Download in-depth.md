# Ipsofacto: Identity Validation and Integrity Verification

**Since 7 December 2026**  
**Project:** [id-ipsofacto-pro](https://github.com/lucianoCircelli/id-ipsofacto-pro)  
**Status:** Experimental

## Overview

Ipsofacto explores public, machine-readable identity declarations and independently checkable evidence. The Go-based `idctl` tooling adds local validation, deterministic JSON serialization, SHA-256 integrity manifests, and automated verification to the existing publication infrastructure.

## Technologies added

- **Go:** Implements the `idctl` command-line tool and its tests.
- **SHA-256:** Computes a digest of the canonicalized identity document.
- **GitHub Actions:** Runs automated Go tests and integrity verification on configured pushes and pull requests.
- **JSON canonicalization:** Uses a project-defined `ipsofacto-json-v1` serialization approach based on Go's JSON encoding. It is not claimed to implement RFC 8785.

## Commands

From the repository root:

| Command | Function |
|---|---|
| `go run ./cmd/idctl validate` | Validate identity documents and their structure. |
| `go run ./cmd/idctl build` | Canonicalize `identity.json`, calculate its SHA-256 digest, and generate `manifest.json`. |
| `go run ./cmd/idctl verify` | Recalculate the canonical digest and compare it with the existing manifest without rewriting it. |

## Document relationships

1. **`identity.json`** is the identity declaration and input to the build and verification operations.
2. **`manifest.json`** records the source name, canonicalization identifier, digest algorithm, and expected SHA-256 digest.
3. **GitHub Actions** runs `go test -count=1 ./...` and `go run ./cmd/idctl verify` to check the implementation and document-manifest consistency in CI.

### Processing sequence

- `identity.json` → `idctl validate`: check supported document rules.
- `identity.json` → `idctl build`: parse and canonicalize JSON, hash canonical bytes, write `manifest.json`.
- `identity.json` + `manifest.json` → `idctl verify`: independently recompute and compare the digest.
- GitHub Actions → tests + `idctl verify`: report automated pass or failure.

### Manifest fields

| Field | Meaning |
|---|---|
| `schema` | Manifest format identifier, currently `ipsofacto-manifest-v1`. |
| `source` | Identity document filename, currently `identity.json`. |
| `canonicalization` | Serialization profile identifier, currently `ipsofacto-json-v1`. |
| `digest.algorithm` | Hash algorithm, `sha256`. |
| `digest.value` | Hexadecimal digest of the canonicalized JSON bytes. |

## Verification scope and limitations

- Tests have demonstrated that changes to indentation or object-key ordering do not alter the digest for the tested inputs, while changing a value does.
- A matching digest establishes **consistency with the recorded manifest**, not proof of authorship or legal identity.
- A party able to replace both `identity.json` and `manifest.json` could create a new matching pair.
- The canonicalization profile must be specified more precisely and tested across languages before claiming cross-platform interoperability.
- Future work may add cryptographic signatures, trusted public-key binding, and independent verification of external identity claims.

## Publication and privacy

The integrity tooling complements existing public JSON/XML documents, GitHub publication, and Cloudflare endpoints. Only information intentionally designated public should be included in identity declarations or supporting evidence. Publicly asserted claims should remain distinguishable from independently verified facts.
