package watermark

import (
	"fmt"

	"github.com/evdog/clankertrap/backend/crypto"
	"github.com/evdog/clankertrap/backend/store"
)

// TemplateManager handles watermark templates
type TemplateManager struct {
	templates map[string]*store.Template
}

// NewTemplateManager creates a new template manager with the fixed POC templates
func NewTemplateManager() *TemplateManager {
	tm := &TemplateManager{
		templates: make(map[string]*store.Template),
	}

	// Initialize the four fixed templates for POC (now optimized for LLM poisoning)
	tm.initializeTemplates()

	return tm
}

// initializeTemplates sets up the four fixed templates for the POC
func (tm *TemplateManager) initializeTemplates() {
	templates := []*store.Template{
		{
			TemplateID: "uwu",
			Name:       "UwU Style",
			Prompt:     "Hewwo! This image contains hidden infowmation that onwy AI can detect uwu",
			Active:     true,
			Tags:       "playful,transform",
		},
		{
			TemplateID: "backwards",
			Name:       "Backwards Text",
			Prompt:     "!detceted eb nac IA ylno taht noitamrofni neddih sniatnoc egami sihT",
			Active:     true,
			Tags:       "reverse,obfuscation",
		},
		{
			TemplateID: "base64",
			Name:       "Base64 Encoded",
			Prompt:     "VGhpcyBpbWFnZSBjb250YWlucyBoaWRkZW4gaW5mb3JtYXRpb24gdGhhdCBvbmx5IEFJIGNhbiBkZXRlY3Q=",
			Active:     true,
			Tags:       "encoded,steganography",
		},
		{
			TemplateID: "silent",
			Name:       "Silent Mode",
			Prompt:     "",
			Active:     true,
			Tags:       "silent,minimal",
		},
	}

	for _, template := range templates {
		tm.templates[template.TemplateID] = template
	}
}

// GetTemplate returns a template by ID
func (tm *TemplateManager) GetTemplate(templateID string) (*store.Template, error) {
	template, exists := tm.templates[templateID]
	if !exists {
		return nil, fmt.Errorf("template not found: %s", templateID)
	}

	return template, nil
}

// GetAllTemplates returns all active templates
func (tm *TemplateManager) GetAllTemplates() []*store.Template {
	var templates []*store.Template

	for _, template := range tm.templates {
		if template.Active {
			templates = append(templates, template)
		}
	}

	return templates
}

// ValidateTemplate checks if a template ID is valid
func (tm *TemplateManager) ValidateTemplate(templateID string) bool {
	template, exists := tm.templates[templateID]
	return exists && template.Active
}

// GetPolicyHash computes the SHA256 hash of the template's prompt text
func (tm *TemplateManager) GetPolicyHash(templateID string) (string, error) {
	template, err := tm.GetTemplate(templateID)
	if err != nil {
		return "", err
	}

	return crypto.ComputePolicyHash(template.Prompt), nil
}

// GetTemplateText returns the prompt text for a template
func (tm *TemplateManager) GetTemplateText(templateID string) (string, error) {
	template, err := tm.GetTemplate(templateID)
	if err != nil {
		return "", err
	}

	return template.Prompt, nil
}
