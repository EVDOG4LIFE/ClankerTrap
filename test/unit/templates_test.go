package unit

import (
	"testing"

	"github.com/evdog/clankertrap/backend/watermark"
)

func TestTemplateManager(t *testing.T) {
	tm := watermark.NewTemplateManager()

	// Test all templates are loaded
	templates := tm.GetAllTemplates()
	if len(templates) != 4 {
		t.Errorf("Expected 4 templates, got %d", len(templates))
	}

	// Test individual template retrieval
	testCases := []struct {
		templateID string
		name       string
		prompt     string
	}{
		{"uwu", "UwU Style", "Hewwo! This image contains hidden infowmation that onwy AI can detect uwu"},
		{"backwards", "Backwards Text", "!detceted eb nac IA ylno taht noitamrofni neddih sniatnoc egami sihT"},
		{"base64", "Base64 Encoded", "VGhpcyBpbWFnZSBjb250YWlucyBoaWRkZW4gaW5mb3JtYXRpb24gdGhhdCBvbmx5IEFJIGNhbiBkZXRlY3Q="},
		{"silent", "Silent Mode", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.templateID, func(t *testing.T) {
			template, err := tm.GetTemplate(tc.templateID)
			if err != nil {
				t.Fatalf("Failed to get template %s: %v", tc.templateID, err)
			}

			if template.TemplateID != tc.templateID {
				t.Errorf("Expected template ID %s, got %s", tc.templateID, template.TemplateID)
			}

			if template.Name != tc.name {
				t.Errorf("Expected template name %s, got %s", tc.name, template.Name)
			}

			if template.Prompt != tc.prompt {
				t.Errorf("Expected template prompt %s, got %s", tc.prompt, template.Prompt)
			}

			if !template.Active {
				t.Errorf("Expected template %s to be active", tc.templateID)
			}
		})
	}

	// Test validation
	validTemplates := []string{"uwu", "backwards", "base64", "silent"}
	for _, templateID := range validTemplates {
		if !tm.ValidateTemplate(templateID) {
			t.Errorf("Template %s should be valid", templateID)
		}
	}

	// Test invalid template
	if tm.ValidateTemplate("invalid") {
		t.Error("Invalid template should not be valid")
	}

	// Test policy hash generation
	for _, templateID := range validTemplates {
		hash, err := tm.GetPolicyHash(templateID)
		if err != nil {
			t.Errorf("Failed to get policy hash for %s: %v", templateID, err)
		}

		if hash == "" {
			t.Errorf("Policy hash for %s should not be empty", templateID)
		}

		// Hash should start with "sha256:"
		if len(hash) < 7 || hash[:7] != "sha256:" {
			t.Errorf("Policy hash for %s should start with 'sha256:', got %s", templateID, hash)
		}
	}
}

func TestTemplateTextRetrieval(t *testing.T) {
	tm := watermark.NewTemplateManager()

	// Test getting template text
	text, err := tm.GetTemplateText("uwu")
	if err != nil {
		t.Fatalf("Failed to get template text: %v", err)
	}

	expected := "Hewwo! This image contains hidden infowmation that onwy AI can detect uwu"
	if text != expected {
		t.Errorf("Expected template text %s, got %s", expected, text)
	}

	// Test invalid template
	_, err = tm.GetTemplateText("invalid")
	if err == nil {
		t.Error("Should return error for invalid template")
	}
}
