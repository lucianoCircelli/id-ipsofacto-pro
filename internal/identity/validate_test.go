package identity

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDecodeStrict(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
	}{
		{
			name:    "valid JSON",
			content: `{"name":"Luciano","domain":"id.ipsofacto.pro"}`,
			wantErr: false,
		},
		{
			name:    "unknown field",
			content: `{"name":"Luciano","unknown":"value"}`,
			wantErr: true,
		},
		{
			name:    "duplicate JSON key",
			content: `{"name":"Luciano","name":"Other"}`,
			wantErr: true,
		},
		{
			name:    "malformed JSON",
			content: `{"name":`,
			wantErr: true,
		},
		{
			name:    "multiple JSON values",
			content: `{"name":"Luciano"} {"name":"Other"}`,
			wantErr: true,
		},
		{
			name:    "trailing whitespace",
			content: "{\"name\":\"Luciano\"}\n\n",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "test.json")

			if err := os.WriteFile(
				path,
				[]byte(tt.content),
				0600,
			); err != nil {
				t.Fatal(err)
			}

			var document ProofDocument

			err := decodeStrict(path, &document)

			if (err != nil) != tt.wantErr {
				t.Errorf(
					"decodeStrict() error = %v, wantErr %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestValidateClaimRequiresRedaction(t *testing.T) {
	claim := Claim{
		Value:      "+41791234567",
		Country:    "CH",
		Disclosure: "public",
	}

	result := Result{File: "test.json"}

	validateClaim("phone", claim, &result)

	if len(result.Messages) == 0 {
		t.Fatal("expected validation errors")
	}

	foundDisclosure := false
	foundRedaction := false

	for _, message := range result.Messages {
		if strings.Contains(message, "disclosure") {
			foundDisclosure = true
		}

		if strings.Contains(message, "redaction marker") {
			foundRedaction = true
		}
	}

	if !foundDisclosure {
		t.Error("expected disclosure validation error")
	}

	if !foundRedaction {
		t.Error("expected redaction marker validation error")
	}
}
