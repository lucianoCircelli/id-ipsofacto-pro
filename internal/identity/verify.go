package identity

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Verify(root string) error {
	// Read the existing manifest.
	manifestPath := filepath.Join(root, "manifest.json")

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}

	var manifest Manifest

	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("decode manifest: %w", err)
	}

	// Check the manifest's declared format.
	if manifest.Schema != "ipsofacto-manifest-v1" {
		return fmt.Errorf("unsupported manifest schema")
	}

	if manifest.Source != "identity.json" {
		return fmt.Errorf("unexpected identity source")
	}

	if manifest.Canonicalization != "ipsofacto-json-v1" {
		return fmt.Errorf("unsupported canonicalization")
	}

	if manifest.Digest.Algorithm != "sha256" {
		return fmt.Errorf("unsupported digest algorithm")
	}

	// Read the identity document.
	source := filepath.Join(root, manifest.Source)

	identityData, err := os.ReadFile(source)
	if err != nil {
		return fmt.Errorf("read identity: %w", err)
	}

	// Reject duplicate JSON keys.
	if err := checkDuplicateKeys(identityData); err != nil {
		return fmt.Errorf("invalid identity: %w", err)
	}

	// Decode using the same number representation as Build.
	decoder := json.NewDecoder(
		bytes.NewReader(identityData),
	)
	decoder.UseNumber()

	var document any

	if err := decoder.Decode(&document); err != nil {
		return fmt.Errorf("decode identity: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("identity contains trailing data")
	}

	if _, ok := document.(map[string]any); !ok {
		return fmt.Errorf("identity must be a JSON object")
	}

	// Reproduce canonical JSON.
	canonical, err := json.Marshal(document)
	if err != nil {
		return fmt.Errorf("canonicalize identity: %w", err)
	}

	// Calculate SHA-256.
	sum := sha256.Sum256(canonical)
	actual := hex.EncodeToString(sum[:])

	// Compare with the recorded digest.
	if actual != manifest.Digest.Value {
		return fmt.Errorf(
			"digest mismatch: expected %s, calculated %s",
			manifest.Digest.Value,
			actual,
		)
	}

	return nil
}
