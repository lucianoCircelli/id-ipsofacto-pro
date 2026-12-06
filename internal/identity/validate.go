package identity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const expectedDomain = "id.ipsofacto.pro"

var redactionMarker = regexp.MustCompile(`[*xX•]`)

type ProofDocument struct {
	Name             string              `json:"name"`
	Domain           string              `json:"domain"`
	PublicationDate  string              `json:"publicationDate"`
	AlternateFormats map[string]string   `json:"alternateFormats,omitempty"`
	Claims           map[string]Claim    `json:"claims,omitempty"`
	Resources        map[string][]string `json:"resources,omitempty"`
}

type Claim struct {
	Value      string `json:"value"`
	Country    string `json:"country"`
	Disclosure string `json:"disclosure"`
}

type Directory struct {
	Services []Service `json:"services"`
}

type Service struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Role string `json:"role"`
}

type Result struct {
	File     string
	Messages []string
}

func ValidateRepository(root string) ([]Result, error) {
	proofFiles := []string{
		"proof.json",
		"proof-contact.json",
		"proof-resources.json",
	}

	results := make([]Result, 0, len(proofFiles)+1)

	for _, name := range proofFiles {
		result, err := validateProof(root, name)
		if err != nil {
			return nil, err
		}

		results = append(results, result)
	}

	result, err := validateDirectory(root, "directory.json")
	if err != nil {
		return nil, err
	}

	results = append(results, result)
	return results, nil
}

func validateProof(root, name string) (Result, error) {
	path := filepath.Join(root, name)

	var document ProofDocument
	if err := decodeStrict(path, &document); err != nil {
		return Result{}, err
	}

	result := Result{File: name}

	if strings.TrimSpace(document.Name) == "" {
		result.Messages = append(result.Messages, "missing required field: name")
	}

	if document.Domain != expectedDomain {
		result.Messages = append(
			result.Messages,
			fmt.Sprintf(
				"domain must be %q, got %q",
				expectedDomain,
				document.Domain,
			),
		)
	}

	if err := validateDate(document.PublicationDate); err != nil {
		result.Messages = append(
			result.Messages,
			"invalid publicationDate: "+err.Error(),
		)
	}

	for format, reference := range document.AlternateFormats {
		if strings.TrimSpace(format) == "" {
			result.Messages = append(
				result.Messages,
				"alternateFormats contains an empty format name",
			)
		}

		if err := validateLocalReference(root, reference); err != nil {
			result.Messages = append(
				result.Messages,
				fmt.Sprintf(
					"alternate format %q: %v",
					format,
					err,
				),
			)
		}
	}

	for claimName, claim := range document.Claims {
		validateClaim(claimName, claim, &result)
	}

	for category, resources := range document.Resources {
		if strings.TrimSpace(category) == "" {
			result.Messages = append(
				result.Messages,
				"resources contains an empty category",
			)
		}

		if len(resources) == 0 {
			result.Messages = append(
				result.Messages,
				fmt.Sprintf(
					"resource category %q is empty",
					category,
				),
			)
		}

		for index, resource := range resources {
			if err := validateHTTPSURL(resource); err != nil {
				result.Messages = append(
					result.Messages,
					fmt.Sprintf(
						"resources.%s[%d]: %v",
						category,
						index,
						err,
					),
				)
			}
		}
	}

	return result, nil
}

func validateDirectory(root, name string) (Result, error) {
	path := filepath.Join(root, name)

	var directory Directory
	if err := decodeStrict(path, &directory); err != nil {
		return Result{}, err
	}

	result := Result{File: name}

	if len(directory.Services) == 0 {
		result.Messages = append(
			result.Messages,
			"services must contain at least one service",
		)

		return result, nil
	}

	names := make(map[string]struct{})
	roles := make(map[string]struct{})

	for index, service := range directory.Services {
		prefix := fmt.Sprintf("services[%d]", index)

		if strings.TrimSpace(service.Name) == "" {
			result.Messages = append(
				result.Messages,
				prefix+".name is required",
			)
		} else {
			key := strings.ToLower(strings.TrimSpace(service.Name))

			if _, exists := names[key]; exists {
				result.Messages = append(
					result.Messages,
					prefix+".name is duplicated: "+service.Name,
				)
			}

			names[key] = struct{}{}
		}

		if err := validateHTTPSURL(service.URL); err != nil {
			result.Messages = append(
				result.Messages,
				prefix+".url: "+err.Error(),
			)
		}

		if strings.TrimSpace(service.Role) == "" {
			result.Messages = append(
				result.Messages,
				prefix+".role is required",
			)
		} else {
			key := strings.ToLower(strings.TrimSpace(service.Role))

			if _, exists := roles[key]; exists {
				result.Messages = append(
					result.Messages,
					prefix+".role is duplicated: "+service.Role,
				)
			}

			roles[key] = struct{}{}
		}
	}

	return result, nil
}

func validateClaim(name string, claim Claim, result *Result) {
	prefix := "claims." + name

	if strings.TrimSpace(claim.Value) == "" {
		result.Messages = append(
			result.Messages,
			prefix+".value is required",
		)
	}

	if strings.TrimSpace(claim.Country) == "" {
		result.Messages = append(
			result.Messages,
			prefix+".country is required",
		)
	}

	if claim.Disclosure != "redacted" {
		result.Messages = append(
			result.Messages,
			prefix+".disclosure must be \"redacted\"",
		)
	}

	if !redactionMarker.MatchString(claim.Value) {
		result.Messages = append(
			result.Messages,
			prefix+".value does not contain a redaction marker",
		)
	}

	switch strings.ToLower(name) {
	case "iban":
		if !strings.HasPrefix(claim.Value, claim.Country) {
			result.Messages = append(
				result.Messages,
				prefix+".value must begin with its country code",
			)
		}

	case "phone":
		if !strings.HasPrefix(claim.Value, "+") {
			result.Messages = append(
				result.Messages,
				prefix+".value must begin with +",
			)
		}
	}
}

func decodeStrict(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := checkDuplicateKeys(data); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("%s: invalid JSON: %w", path, err)
	}

	var trailing any
	err = decoder.Decode(&trailing)

	if err == nil {
		return fmt.Errorf("%s: contains multiple JSON values", path)
	}

	if !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: trailing data: %w", path, err)
	}

	return nil
}

func checkDuplicateKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))

	return checkJSONValue(decoder)
}

func checkJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}

	switch delimiter {
	case '{':
		seen := make(map[string]bool)

		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}

			key, ok := keyToken.(string)
			if !ok {
				return fmt.Errorf("invalid JSON object key")
			}

			if seen[key] {
				return fmt.Errorf(
					"duplicate JSON key %q",
					key,
				)
			}

			seen[key] = true

			if err := checkJSONValue(decoder); err != nil {
				return err
			}
		}

		_, err := decoder.Token()
		return err

	case '[':
		for decoder.More() {
			if err := checkJSONValue(decoder); err != nil {
				return err
			}
		}

		_, err := decoder.Token()
		return err
	}

	return nil
}

func validateDate(value string) error {
	if strings.TrimSpace(value) == "" {
		return errors.New("value is required")
	}

	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		return errors.New("must use YYYY-MM-DD")
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if date.After(today) {
		return errors.New("must not be in the future")
	}

	return nil
}

func validateLocalReference(root, reference string) error {
	if !strings.HasPrefix(reference, "/") {
		return errors.New("must be an absolute site path beginning with /")
	}

	cleaned := filepath.Clean(strings.TrimPrefix(reference, "/"))
	path := filepath.Join(root, cleaned)

	relative, err := filepath.Rel(root, path)
	if err != nil {
		return err
	}

	if relative == ".." || strings.HasPrefix(relative, "../") {
		return errors.New("must not escape the repository root")
	}

	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("referenced file %q does not exist", cleaned)
	}

	if info.IsDir() {
		return fmt.Errorf("reference %q is a directory", cleaned)
	}

	return nil
}

func validateHTTPSURL(value string) error {
	parsed, err := url.ParseRequestURI(value)
	if err != nil {
		return fmt.Errorf("invalid URL %q", value)
	}

	if parsed.Scheme != "https" {
		return fmt.Errorf("URL must use HTTPS: %q", value)
	}

	if parsed.Host == "" {
		return fmt.Errorf("URL has no host: %q", value)
	}

	return nil
}
