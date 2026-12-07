package identity

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildDeterministic(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "identity.json")

	first := `{"name":"Luciano","version":1}`
	second := `{
		"version": 1,
		"name": "Luciano"
	}`

	if err := os.WriteFile(source, []byte(first), 0600); err != nil {
		t.Fatal(err)
	}

	manifest1, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(source, []byte(second), 0600); err != nil {
		t.Fatal(err)
	}

	manifest2, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}

	if manifest1.Digest.Value != manifest2.Digest.Value {
		t.Fatalf(
			"different digests: %s != %s",
			manifest1.Digest.Value,
			manifest2.Digest.Value,
		)
	}
}

func TestBuildContentChange(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "identity.json")

	first := `{"name":"Luciano","version":1}`
	second := `{"name":"Luciano","version":2}`

	if err := os.WriteFile(source, []byte(first), 0600); err != nil {
		t.Fatal(err)
	}

	manifest1, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(source, []byte(second), 0600); err != nil {
		t.Fatal(err)
	}

	manifest2, err := Build(dir)
	if err != nil {
		t.Fatal(err)
	}

	if manifest1.Digest.Value == manifest2.Digest.Value {
		t.Fatal("digest did not change when identity content changed")
	}
}

func TestBuildRejectsInvalidJSON(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{
			name:    "malformed JSON",
			content: `{"name":`,
		},
		{
			name:    "duplicate JSON key",
			content: `{"name":"Luciano","name":"Other"}`,
		},
		{
			name:    "multiple JSON values",
			content: `{"name":"Luciano"} {"name":"Other"}`,
		},
		{
			name:    "non-object JSON",
			content: `["Luciano"]`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			source := filepath.Join(dir, "identity.json")

			if err := os.WriteFile(
				source,
				[]byte(tt.content),
				0600,
			); err != nil {
				t.Fatal(err)
			}

			_, err := Build(dir)
			if err == nil {
				t.Fatal("expected build to reject invalid input")
			}

			manifest := filepath.Join(dir, "manifest.json")

			if _, err := os.Stat(manifest); !os.IsNotExist(err) {
				t.Fatal("manifest should not exist after failed build")
			}
		})
	}
}
