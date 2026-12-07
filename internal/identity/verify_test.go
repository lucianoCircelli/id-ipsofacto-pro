package identity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestVerify(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "identity.json")

	original := `{"name":"Luciano","version":1}`
	modified := `{"name":"Luciano","version":2}`

	if err := os.WriteFile(source, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}

	// Generate the original manifest.
	if _, err := Build(dir); err != nil {
		t.Fatal(err)
	}

	// The original document must verify successfully.
	if err := Verify(dir); err != nil {
		t.Fatalf("original verification failed: %v", err)
	}

	// Modify the identity without rebuilding the manifest.
	if err := os.WriteFile(source, []byte(modified), 0600); err != nil {
		t.Fatal(err)
	}

	// Verification must now fail.
	if err := Verify(dir); err == nil {
		t.Fatal("verification accepted modified identity")
	}
}
