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

type Manifest struct {
	Schema           string `json:"schema"`
	Source           string `json:"source"`
	Canonicalization string `json:"canonicalization"`
	Digest           struct {
		Algorithm string `json:"algorithm"`
		Value     string `json:"value"`
	} `json:"digest"`
}

func Build(root string) (Manifest, error) {
	var manifest Manifest

	source := filepath.Join(root, "identity.json")

	data, err := os.ReadFile(source)
	if err != nil {
		return manifest, fmt.Errorf("read identity.json: %w", err)
	}

	if err := checkDuplicateKeys(data); err != nil {
		return manifest, fmt.Errorf("identity.json: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var document any
	if err := decoder.Decode(&document); err != nil {
		return manifest, fmt.Errorf("decode identity.json: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return manifest, fmt.Errorf("identity.json contains multiple JSON values")
	} else if err != io.EOF {
		return manifest, fmt.Errorf("identity.json trailing data: %w", err)
	}

	if _, ok := document.(map[string]any); !ok {
		return manifest, fmt.Errorf("identity.json must contain a JSON object")
	}

	canonical, err := json.Marshal(document)
	if err != nil {
		return manifest, fmt.Errorf("canonicalize identity.json: %w", err)
	}

	digest := sha256.Sum256(canonical)

	manifest.Schema = "ipsofacto-manifest-v1"
	manifest.Source = "identity.json"
	manifest.Canonicalization = "ipsofacto-json-v1"
	manifest.Digest.Algorithm = "sha256"
	manifest.Digest.Value = hex.EncodeToString(digest[:])

	output, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return manifest, err
	}

	output = append(output, '\n')

	target := filepath.Join(root, "manifest.json")

	if err := os.WriteFile(target, output, 0644); err != nil {
		return manifest, fmt.Errorf("write manifest.json: %w", err)
	}

	return manifest, nil
}
